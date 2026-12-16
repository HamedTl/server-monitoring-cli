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
			return fmt.Sprintf("%.2f %s", value, unit)
		}
		value /= 1024
	}

	return "0 B"
}

func prettyUptime(seconds float64) string {
	s := uint64(seconds)

	d := s / 86400
	h := (s % 86400) / 3600
	m := (s % 3600) / 60

	return fmt.Sprintf("%dd %dh %dm", d, h, m)
}

func WriteText(
	w io.Writer,
	section string,
	s model.Snapshot,
) error {
	var b strings.Builder

	if section == "status" || section == "system" {
		fmt.Fprintf(&b, "Sentinel - Server Monitoring\n\n")
		fmt.Fprintf(&b, "Host:       %s\n", s.Hostname)
		fmt.Fprintf(&b, "Uptime:     %s\n",
			prettyUptime(s.UptimeSeconds))
		fmt.Fprintf(&b, "Load Avg:   %.2f, %.2f, %.2f\n",
			s.LoadAverage[0],
			s.LoadAverage[1],
			s.LoadAverage[2])
	}

	if section == "status" || section == "cpu" {
		fmt.Fprintf(&b,
			"\nCPU\n  Usage:        %.1f%%\n  Logical CPUs: %d\n",
			s.CPU.UsagePercent,
			s.CPU.LogicalCPUs)
	}

	if section == "status" || section == "memory" {
		fmt.Fprintf(&b,
			"\nMemory\n  Total:     %s\n  Used:      %s (%.1f%%)\n  Available: %s\n",
			prettyBytes(s.Memory.TotalBytes),
			prettyBytes(s.Memory.UsedBytes),
			s.Memory.UsagePercent,
			prettyBytes(s.Memory.AvailableBytes))
	}

	if section == "status" || section == "disk" {
		fmt.Fprintf(&b,
			"\nDisk (%s)\n  Total:     %s\n  Used:      %s (%.1f%%)\n  Available: %s\n",
			s.Disk.Path,
			prettyBytes(s.Disk.TotalBytes),
			prettyBytes(s.Disk.UsedBytes),
			s.Disk.UsagePercent,
			prettyBytes(s.Disk.AvailableBytes))
	}

	_, err := io.WriteString(w, b.String())
	return err
}
