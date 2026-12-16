package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func prettyBytes(n uint64) string {
	value := float64(n)

	for _, unit := range []string{
		"B", "KiB", "MiB", "GiB", "TiB", "PiB",
	} {
		if value < 1024 || unit == "PiB" {
			return fmt.Sprintf(
				"%.2f %s",
				value,
				unit,
			)
		}

		value /= 1024
	}

	return "0 B"
}

func prettyRate(rate float64) string {
	if rate < 0 {
		rate = 0
	}

	for _, unit := range []string{
		"B/s", "KiB/s", "MiB/s", "GiB/s", "TiB/s",
	} {
		if rate < 1024 || unit == "TiB/s" {
			return fmt.Sprintf(
				"%.2f %s",
				rate,
				unit,
			)
		}

		rate /= 1024
	}

	return "0 B/s"
}

func prettyUptime(seconds float64) string {
	s := uint64(seconds)

	return fmt.Sprintf(
		"%dd %dh %dm",
		s/86400,
		(s%86400)/3600,
		(s%3600)/60,
	)
}

func WriteText(
	w io.Writer,
	section string,
	s model.Snapshot,
) error {
	var b strings.Builder

	if section == "status" || section == "system" {
		fmt.Fprintf(
			&b,
			"Sentinel - Server Monitoring\n\n",
		)

		fmt.Fprintf(
			&b,
			"Host:       %s\n",
			s.Hostname,
		)

		fmt.Fprintf(
			&b,
			"Uptime:     %s\n",
			prettyUptime(s.UptimeSeconds),
		)

		fmt.Fprintf(
			&b,
			"Load Avg:   %.2f, %.2f, %.2f\n",
			s.LoadAverage[0],
			s.LoadAverage[1],
			s.LoadAverage[2],
		)
	}

	if section == "status" || section == "cpu" {
		fmt.Fprintf(
			&b,
			"\nCPU\n  Usage:        %.1f%%\n  Logical CPUs: %d\n",
			s.CPU.UsagePercent,
			s.CPU.LogicalCPUs,
		)
	}

	if section == "status" || section == "memory" {
		fmt.Fprintf(
			&b,
			"\nMemory\n  Total:     %s\n  Used:      %s (%.1f%%)\n  Available: %s\n",
			prettyBytes(s.Memory.TotalBytes),
			prettyBytes(s.Memory.UsedBytes),
			s.Memory.UsagePercent,
			prettyBytes(s.Memory.AvailableBytes),
		)
	}

	if section == "status" || section == "disk" {
		fmt.Fprintf(
			&b,
			"\nDisk (%s)\n  Total:     %s\n  Used:      %s (%.1f%%)\n  Available: %s\n",
			s.Disk.Path,
			prettyBytes(s.Disk.TotalBytes),
			prettyBytes(s.Disk.UsedBytes),
			s.Disk.UsagePercent,
			prettyBytes(s.Disk.AvailableBytes),
		)
	}

	if section == "status" {
		writeNetworkSection(
			&b,
			s.Network,
		)

		if len(s.Alerts) != 0 {
			b.WriteString("\nWARNINGS\n")

			for _, a := range s.Alerts {
				fmt.Fprintf(
					&b,
					"  ! %s\n",
					a.Message,
				)
			}
		}
	}

	_, err := io.WriteString(
		w,
		b.String(),
	)

	return err
}

func writeNetworkSection(
	w io.Writer,
	stats []model.NetworkStats,
) {
	fmt.Fprintln(w, "\nNetwork")

	if len(stats) == 0 {
		fmt.Fprintln(
			w,
			"  No stable interfaces found",
		)
	}

	for _, n := range stats {
		fmt.Fprintf(
			w,
			"  %s  RX: %s  TX: %s  Total RX: %s  Total TX: %s\n",
			n.Interface,
			prettyRate(n.RXBytesPerSecond),
			prettyRate(n.TXBytesPerSecond),
			prettyBytes(n.RXBytes),
			prettyBytes(n.TXBytes),
		)
	}
}

func WriteNetworks(
	w io.Writer,
	stats []model.NetworkStats,
) error {
	var b strings.Builder

	writeNetworkSection(
		&b,
		stats,
	)

	_, err := io.WriteString(
		w,
		b.String(),
	)

	return err
}

func WriteProcesses(
	w io.Writer,
	stats []model.ProcessStats,
) error {
	var b strings.Builder

	fmt.Fprintln(
		&b,
		"PID       CPU%       RSS          NAME",
	)

	for _, p := range stats {
		fmt.Fprintf(
			&b,
			"%-9d %-10.1f %-12s %s\n",
			p.PID,
			p.CPUPercent,
			prettyBytes(p.RSSBytes),
			p.Name,
		)
	}

	_, err := io.WriteString(
		w,
		b.String(),
	)

	return err
}

func WriteCheck(
	w io.Writer,
	c model.CheckResult,
) error {
	status := "DOWN"

	if c.OK {
		status = "UP"
	}

	_, err := fmt.Fprintf(
		w,
		"%s %s %s (%.2f ms)\n",
		strings.ToUpper(c.Type),
		status,
		c.Target,
		c.LatencyMS,
	)

	if err != nil {
		return err
	}

	if c.Error != "" {
		_, err = fmt.Fprintln(
			w,
			"Reason:",
			c.Error,
		)
	}

	return err
}
