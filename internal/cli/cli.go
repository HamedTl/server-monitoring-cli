package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/collector"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
	"github.com/HamedTl/server-monitoring-cli/internal/output"
)

const version = "1.0.0"

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Sentinel - Server Monitoring CLI

Usage:
  sentinel <command> [flags]

Commands:
  status             Full system overview
  cpu                CPU usage and logical CPU count
  memory             RAM usage
  disk               Filesystem usage
  system             Hostname, uptime, load average
  watch              Continuously print status

Global commands:
  sentinel --help
  sentinel --version

Examples:
  sentinel status
  sentinel status --json
  sentinel disk --path /var
  sentinel watch --interval 2s

Use sentinel <command> --help for command flags.
`)
}

func write(
	w io.Writer,
	jsonOutput bool,
	section string,
	snapshot model.Snapshot,
) error {
	if jsonOutput {
		return output.WriteJSON(w, section, snapshot)
	}

	return output.WriteText(w, section, snapshot)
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
		fmt.Fprintln(stdout, "sentinel", version)
		return 0

	case "status", "cpu", "memory",
		"disk", "system", "watch":

	default:
		fmt.Fprintf(stderr,
			"unknown command: %s\n", command)
		printHelp(stderr)
		return 2
	}

	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)

	jsonOutput := fs.Bool(
		"json", false, "print JSON instead of text",
	)

	var path *string

	if command == "status" ||
		command == "disk" ||
		command == "watch" {
		path = fs.String("path", "/", "filesystem path")
	}

	var interval *time.Duration

	if command == "watch" {
		interval = fs.Duration(
			"interval",
			2*time.Second,
			"refresh interval (e.g. 2s)",
		)
	}

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(),
			"Usage: sentinel %s [flags]\n", command)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintln(stderr,
			"unexpected positional arguments:", fs.Args())
		return 2
	}

	if command == "watch" && *interval <= 0 {
		fmt.Fprintln(stderr,
			"--interval must be positive")
		return 2
	}

	var snapshot model.Snapshot
	var err error

	switch command {
	case "status":
		snapshot, err = monitor.New().Collect(ctx, *path)

	case "cpu":
		snapshot.CPU, err = collector.MeasureCPU(
			ctx, time.Second,
		)

	case "memory":
		snapshot.Memory, err = collector.ReadMemory()

	case "disk":
		snapshot.Disk, err = collector.ReadDisk(*path)

	case "system":
		var sys model.SystemStats
		sys, err = collector.ReadSystem()

		if err == nil {
			snapshot.Hostname = sys.Hostname
			snapshot.UptimeSeconds = sys.UptimeSeconds
			snapshot.LoadAverage = sys.LoadAverage
		}

	case "watch":
		err = monitor.New().Watch(
			ctx,
			*path,
			*interval,
			func(s model.Snapshot) error {
				if *jsonOutput {
					return output.WriteJSONLine(stdout, s)
				}

				if _, e := fmt.Fprintln(
					stdout, "\n---",
				); e != nil {
					return e
				}

				return write(stdout, false, "status", s)
			},
		)
	}

	if err == nil && command != "watch" {
		err = write(
			stdout,
			*jsonOutput,
			command,
			snapshot,
		)
	}

	if errors.Is(err, context.Canceled) &&
		ctx.Err() != nil {
		return 0
	}

	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	return 0
}
