package dashboard

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/alerts"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
	"github.com/HamedTl/server-monitoring-cli/internal/monitor"
)

func Bar(percent float64, width int) string {
	if width < 1 {
		width = 1
	}

	if math.IsNaN(percent) || math.IsInf(percent, 0) {
		percent = 0
	}

	percent = math.Max(0, math.Min(100, percent))

	filled := int(math.Round(
		percent * float64(width) / 100,
	))

	return "[" +
		strings.Repeat("#", filled) +
		strings.Repeat("-", width-filled) +
		"]"
}

func rate(n float64) string {
	if n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
		n = 0
	}

	units := []string{
		"B/s",
		"KiB/s",
		"MiB/s",
		"GiB/s",
	}

	i := 0

	for n >= 1024 && i < len(units)-1 {
		n /= 1024
		i++
	}

	return fmt.Sprintf("%.1f %s", n, units[i])
}

func Render(s model.Snapshot) string {
	var b strings.Builder

	fmt.Fprintf(
		&b,
		"SENTINEL v3 | %s | %s\n",
		s.Hostname,
		s.Timestamp.Local().Format(
			"2006-01-02 15:04:05",
		),
	)

	fmt.Fprintf(
		&b,
		"Uptime: %.0f seconds | Load: %.2f %.2f %.2f\n\n",
		s.UptimeSeconds,
		s.LoadAverage[0],
		s.LoadAverage[1],
		s.LoadAverage[2],
	)

	fmt.Fprintf(
		&b,
		"CPU     %6.1f%% %s (%d logical)\n",
		s.CPU.UsagePercent,
		Bar(s.CPU.UsagePercent, 22),
		s.CPU.LogicalCPUs,
	)

	fmt.Fprintf(
		&b,
		"RAM     %6.1f%% %s\n",
		s.Memory.UsagePercent,
		Bar(s.Memory.UsagePercent, 22),
	)

	fmt.Fprintf(
		&b,
		"Disk    %6.1f%% %s (%s)\n",
		s.Disk.UsagePercent,
		Bar(s.Disk.UsagePercent, 22),
		s.Disk.Path,
	)

	fmt.Fprintln(&b, "\nNETWORK (receive / transmit)")

	if len(s.Network) == 0 {
		fmt.Fprintln(&b, "  No stable interfaces")
	}

	for i, n := range s.Network {
		if i >= 8 {
			fmt.Fprintf(
				&b,
				"  ... %d more interfaces\n",
				len(s.Network)-i,
			)
			break
		}

		fmt.Fprintf(
			&b,
			"  %-12s  RX %-13s TX %s\n",
			n.Interface,
			rate(n.RXBytesPerSecond),
			rate(n.TXBytesPerSecond),
		)
	}

	if len(s.Alerts) > 0 {
		fmt.Fprintln(&b, "\nALERTS")

		for _, a := range s.Alerts {
			fmt.Fprintf(
				&b,
				"  ! %s\n",
				a.Message,
			)
		}
	}

	fmt.Fprintln(
		&b,
		"\nPress q then Enter to quit, or Ctrl+C.",
	)

	return b.String()
}

func Run(
	ctx context.Context,
	opts monitor.Options,
	interval time.Duration,
	thresholds alerts.Thresholds,
	input *os.File,
	output io.Writer,
) error {
	if input == nil {
		return fmt.Errorf(
			"dashboard requires a readable input file",
		)
	}

	if interval <= 0 {
		return fmt.Errorf(
			"dashboard interval must be positive",
		)
	}

	if err := thresholds.Validate(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	if _, err := io.WriteString(
		output,
		"\x1b[?1049h\x1b[?25l",
	); err != nil {
		return err
	}

	defer io.WriteString(
		output,
		"\x1b[?25h\x1b[?1049l",
	)

	if _, err := io.WriteString(
		output,
		"\x1b[2J\x1b[H"+
			"Waiting for first sample...\n"+
			"Press q then Enter to quit.\n",
	); err != nil {
		return err
	}

	done := make(chan error, 1)

	go func() {
		done <- monitor.New().WatchWithOptions(
			ctx,
			opts,
			interval,
			func(s model.Snapshot) error {
				found, err := alerts.Evaluate(
					s,
					thresholds,
				)
				if err != nil {
					return err
				}

				s.Alerts = found

				_, err = io.WriteString(
					output,
					"\x1b[2J\x1b[H"+Render(s),
				)

				return err
			},
		)
	}()

	var pending []byte

	for {
		select {
		case err := <-done:
			return err
		default:
		}

		if ctx.Err() != nil {
			cancel()
			return <-done
		}

		quit, eof, err := readCommand(
			input,
			&pending,
			150*time.Millisecond,
		)

		if err != nil {
			cancel()
			<-done
			return err
		}

		if quit || eof {
			cancel()
			return <-done
		}
	}
}
