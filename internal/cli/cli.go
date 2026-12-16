package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/alerts"
	"github.com/HamedTl/server-monitoring-cli/internal/collector"
	"github.com/HamedTl/server-monitoring-cli/internal/health"
	"github.com/HamedTl/server-monitoring-cli/internal/history"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
	"github.com/HamedTl/server-monitoring-cli/internal/output"
)

const version = "2.0.0"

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
  watch        Periodic snapshots, warnings and JSONL logging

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
		"processes", "check", "watch":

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

	var path *string
	var iface *string
	var sortBy *string
	var url *string
	var tcp *string
	var logPath *string

	var interval *time.Duration
	var timeout *time.Duration

	var limit *int

	var cpuWarn *float64
	var memoryWarn *float64
	var diskWarn *float64

	// Filesystem flags.
	if command == "status" ||
		command == "disk" ||
		command == "watch" {
		path = fs.String(
			"path",
			"/",
			"filesystem path",
		)
	}

	// Network flags.
	if command == "status" ||
		command == "network" ||
		command == "watch" {
		iface = fs.String(
			"interface",
			"",
			"network interface (default: all)",
		)
	}

	// Sampling interval flags.
	if command == "watch" ||
		command == "network" ||
		command == "processes" {
		interval = fs.Duration(
			"interval",
			2*time.Second,
			"sample interval",
		)
	}

	// Resource warning flags.
	if command == "status" ||
		command == "watch" {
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

	// Watch history log.
	if command == "watch" {
		logPath = fs.String(
			"log",
			"",
			"append snapshots to JSONL file",
		)
	}

	// Process flags.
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

	// Health check flags.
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

	// Parse command flags.
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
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

	// Validate sample interval.
	if interval != nil && *interval <= 0 {
		fmt.Fprintln(
			stderr,
			"--interval must be positive",
		)
		return 2
	}

	// Validate process flags.
	if command == "processes" {
		if *limit < 1 ||
			*limit > 1000 ||
			(*sortBy != "cpu" &&
				*sortBy != "memory") {
			fmt.Fprintln(
				stderr,
				"--sort must be cpu/memory and --limit must be 1..1000",
			)
			return 2
		}
	}

	// Validate health check flags.
	if command == "check" {
		if *timeout <= 0 ||
			(*url == "") == (*tcp == "") {
			fmt.Fprintln(
				stderr,
				"specify exactly one of --url or --tcp and a positive --timeout",
			)
			return 2
		}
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

	// Configure warning thresholds.
	thresholds := alerts.Thresholds{}

	if cpuWarn != nil {
		thresholds = alerts.Thresholds{
			CPU:    *cpuWarn,
			Memory: *memoryWarn,
			Disk:   *diskWarn,
		}

		if err := thresholds.Validate(); err != nil {
			fmt.Fprintln(stderr, err)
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

	case "watch":
		var logger *history.Writer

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

				if logger != nil {
					e = logger.Append(snapshot)

					if e != nil {
						return e
					}
				}

				if *asJSON {
					return output.WriteJSONLine(
						stdout,
						snapshot,
					)
				}

				_, e = fmt.Fprintln(
					stdout,
					"\n---",
				)

				if e != nil {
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

	// Normal cancellation is not a runtime failure.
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
