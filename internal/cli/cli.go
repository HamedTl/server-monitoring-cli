package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/alerts"
	"github.com/HamedTl/server-monitoring-cli/internal/collector"
	"github.com/HamedTl/server-monitoring-cli/internal/dashboard"
	"github.com/HamedTl/server-monitoring-cli/internal/health"
	"github.com/HamedTl/server-monitoring-cli/internal/history"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
	"github.com/HamedTl/server-monitoring-cli/internal/notify"
	"github.com/HamedTl/server-monitoring-cli/internal/output"
)

const version = "3.0.0"

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Sentinel - Linux Server Monitoring CLI

Usage:
  sentinel <command> [flags]

Commands:
  status       CPU, RAM, disk, system, network and optional warnings
  cpu          CPU usage
  memory       RAM usage
  disk         Disk filesystem usage
  system       Hostname, uptime and load average
  network      Network interface RX/TX rates
  processes    List top processes by CPU or memory
  check        HTTP or TCP connectivity check
  watch        Periodic snapshots, warnings, JSONL and webhook alerts
  dashboard    Live terminal dashboard (q then Enter to quit)

Global commands:
  sentinel --help
  sentinel --version

Examples:
  sentinel status --json
  sentinel status --cpu-warning 80 --memory-warning 85
  sentinel network --interface eth0 --interval 2s
  sentinel processes --sort memory --limit 5
  sentinel check --url https://example.com --timeout 3s
  sentinel check --tcp localhost:5432
  sentinel watch --interval 5s --log metrics.jsonl
  sentinel watch --cpu-warning 80 --webhook https://example.com/hook
  sentinel dashboard --interval 2s

Use sentinel <command> --help for its flags.
`)
}

func write(
	w io.Writer,
	asJSON bool,
	section string,
	s model.Snapshot,
) error {
	if asJSON {
		return output.WriteJSON(
			w,
			section,
			s,
		)
	}

	return output.WriteText(
		w,
		section,
		s,
	)
}

func Run(
	ctx context.Context,
	args []string,
	stdout, stderr io.Writer,
) int {
	if len(args) == 0 {
		printHelp(stderr)
		return 2
	}

	command := args[0]

	switch command {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0

	case "-v", "--version":
		fmt.Fprintln(
			stdout,
			"sentinel",
			version,
		)
		return 0

	case "status", "cpu", "memory",
		"disk", "system", "network",
		"processes", "check", "watch",
		"dashboard":

	default:
		fmt.Fprintf(
			stderr,
			"unknown command: %s\n",
			command,
		)
		printHelp(stderr)
		return 2
	}

	fs := flag.NewFlagSet(
		command,
		flag.ContinueOnError,
	)

	fs.SetOutput(stderr)

	asJSON := fs.Bool(
		"json",
		false,
		"print JSON",
	)

	var path, iface, sortBy, url, tcp *string
	var logPath, webhookURL *string

	var interval, timeout *time.Duration
	var limit *int

	var cpuWarn, memoryWarn, diskWarn *float64

	if command == "status" ||
		command == "disk" ||
		command == "watch" ||
		command == "dashboard" {

		path = fs.String(
			"path",
			"/",
			"filesystem path",
		)
	}

	if command == "status" ||
		command == "network" ||
		command == "watch" ||
		command == "dashboard" {

		iface = fs.String(
			"interface",
			"",
			"network interface (default: all)",
		)
	}

	if command == "watch" ||
		command == "network" ||
		command == "processes" ||
		command == "dashboard" {

		interval = fs.Duration(
			"interval",
			2*time.Second,
			"sample interval",
		)
	}

	if command == "status" ||
		command == "watch" ||
		command == "dashboard" {

		cpuWarn = fs.Float64(
			"cpu-warning",
			0,
			"CPU percent warning (0 disables)",
		)

		memoryWarn = fs.Float64(
			"memory-warning",
			0,
			"RAM percent warning (0 disables)",
		)

		diskWarn = fs.Float64(
			"disk-warning",
			0,
			"disk percent warning (0 disables)",
		)
	}

	if command == "watch" {
		logPath = fs.String(
			"log",
			"",
			"append snapshots to JSONL file",
		)

		webhookURL = fs.String(
			"webhook",
			"",
			"alert webhook URL (or SENTINEL_WEBHOOK_URL)",
		)
	}

	if command == "processes" {
		sortBy = fs.String(
			"sort",
			"cpu",
			"cpu or memory",
		)

		limit = fs.Int(
			"limit",
			10,
			"number of processes (1..1000)",
		)
	}

	if command == "check" {
		url = fs.String(
			"url",
			"",
			"HTTP/HTTPS URL",
		)

		tcp = fs.String(
			"tcp",
			"",
			"TCP host:port",
		)

		timeout = fs.Duration(
			"timeout",
			3*time.Second,
			"request timeout",
		)
	}

	fs.Usage = func() {
		fmt.Fprintf(
			fs.Output(),
			"Usage: sentinel %s [flags]\n",
			command,
		)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if command == "dashboard" && *asJSON {
		fmt.Fprintln(
			stderr,
			"--json is not supported by dashboard",
		)
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintln(
			stderr,
			"unexpected positional arguments:",
			fs.Args(),
		)
		return 2
	}

	if interval != nil && *interval <= 0 {
		fmt.Fprintln(
			stderr,
			"--interval must be positive",
		)
		return 2
	}

	if command == "processes" &&
		(*limit < 1 ||
			*limit > 1000 ||
			(*sortBy != "cpu" &&
				*sortBy != "memory")) {

		fmt.Fprintln(
			stderr,
			"--sort must be cpu/memory and --limit must be 1..1000",
		)
		return 2
	}

	if command == "check" &&
		(*timeout <= 0 ||
			(*url == "") == (*tcp == "")) {

		fmt.Fprintln(
			stderr,
			"specify exactly one of --url or --tcp and a positive --timeout",
		)
		return 2
	}

	if command == "check" {
		var validationErr error

		if *url != "" {
			validationErr = health.ValidateHTTP(
				*url,
			)
		} else {
			validationErr = health.ValidateTCP(
				*tcp,
			)
		}

		if validationErr != nil {
			fmt.Fprintln(
				stderr,
				validationErr,
			)
			return 2
		}
	}

	thresholds := alerts.Thresholds{}

	if cpuWarn != nil {
		thresholds = alerts.Thresholds{
			CPU:    *cpuWarn,
			Memory: *memoryWarn,
			Disk:   *diskWarn,
		}

		if err := thresholds.Validate(); err != nil {
			fmt.Fprintln(
				stderr,
				err,
			)
			return 2
		}
	}

	var s model.Snapshot
	var err error

	switch command {

	case "status":
		s, err = monitor.New().CollectWithOptions(
			ctx,
			monitor.Options{
				Path:      *path,
				Interface: *iface,
			},
		)

		if err == nil {
			s.Alerts, err = alerts.Evaluate(
				s,
				thresholds,
			)
		}

		if err == nil {
			err = write(
				stdout,
				*asJSON,
				command,
				s,
			)
		}

		if err == nil && len(s.Alerts) > 0 {
			return 3
		}

	case "cpu":
		s.CPU, err = collector.MeasureCPU(
			ctx,
			time.Second,
		)

		if err == nil {
			err = write(
				stdout,
				*asJSON,
				command,
				s,
			)
		}

	case "memory":
		s.Memory, err = collector.ReadMemory()

		if err == nil {
			err = write(
				stdout,
				*asJSON,
				command,
				s,
			)
		}

	case "disk":
		s.Disk, err = collector.ReadDisk(
			*path,
		)

		if err == nil {
			err = write(
				stdout,
				*asJSON,
				command,
				s,
			)
		}

	case "system":
		var sys model.SystemStats

		sys, err = collector.ReadSystem()

		if err == nil {
			s.Hostname = sys.Hostname
			s.UptimeSeconds = sys.UptimeSeconds
			s.LoadAverage = sys.LoadAverage
		}

		if err == nil {
			err = write(
				stdout,
				*asJSON,
				command,
				s,
			)
		}

	case "network":
		var stats []model.NetworkStats

		stats, err = collector.MeasureNetwork(
			ctx,
			*interval,
			*iface,
		)

		if err == nil {
			if *asJSON {
				err = output.WriteValueJSON(
					stdout,
					stats,
				)
			} else {
				err = output.WriteNetworks(
					stdout,
					stats,
				)
			}
		}

	case "processes":
		var stats []model.ProcessStats

		stats, err = collector.MeasureProcesses(
			ctx,
			*interval,
			*sortBy,
			*limit,
		)

		if err == nil {
			if *asJSON {
				err = output.WriteValueJSON(
					stdout,
					stats,
				)
			} else {
				err = output.WriteProcesses(
					stdout,
					stats,
				)
			}
		}

	case "check":
		var result model.CheckResult

		if *url != "" {
			result, err = health.HTTP(
				ctx,
				*url,
				*timeout,
			)
		} else {
			result, err = health.TCP(
				ctx,
				*tcp,
				*timeout,
			)
		}

		if err == nil {
			if *asJSON {
				err = output.WriteValueJSON(
					stdout,
					result,
				)
			} else {
				err = output.WriteCheck(
					stdout,
					result,
				)
			}
		}

		if err == nil && !result.OK {
			return 1
		}

	case "dashboard":
		err = dashboard.Run(
			ctx,
			monitor.Options{
				Path:      *path,
				Interface: *iface,
			},
			*interval,
			thresholds,
			os.Stdin,
			stdout,
		)

	case "watch":
		var logger *history.Writer
		var hook *notify.Webhook

		hookURL := *webhookURL

		if hookURL == "" {
			hookURL = os.Getenv(
				"SENTINEL_WEBHOOK_URL",
			)
		}

		if hookURL != "" {
			hook, err = notify.NewWebhook(
				hookURL,
				5*time.Second,
			)

			if err != nil {
				fmt.Fprintln(
					stderr,
					"invalid webhook configuration:",
					err,
				)
				return 2
			}
		}

		if *logPath != "" {
			logger, err = history.Open(
				*logPath,
			)

			if err != nil {
				break
			}

			defer logger.Close()
		}

		err = monitor.New().WatchWithOptions(
			ctx,
			monitor.Options{
				Path:      *path,
				Interface: *iface,
			},
			*interval,

			func(snapshot model.Snapshot) error {
				var e error

				snapshot.Alerts, e = alerts.Evaluate(
					snapshot,
					thresholds,
				)

				if e != nil {
					return e
				}

				// Persist snapshot history.
				if logger != nil {
					if e = logger.Append(snapshot); e != nil {
						return e
					}
				}

				// Send newly triggered warnings.
				if hook != nil {
					if e = hook.Notify(ctx, snapshot); e != nil {
						fmt.Fprintln(
							stderr,
							"webhook warning:",
							e,
						)
					}
				}

				if *asJSON {
					return output.WriteJSONLine(
						stdout,
						snapshot,
					)
				}

				if _, e = fmt.Fprintln(
					stdout,
					"\n---",
				); e != nil {
					return e
				}

				return write(
					stdout,
					false,
					"status",
					snapshot,
				)
			},
		)
	}

	if errors.Is(err, context.Canceled) &&
		ctx.Err() != nil {
		return 0
	}

	if err != nil {
		fmt.Fprintln(
			stderr,
			"error:",
			err,
		)
		return 1
	}

	return 0
}
