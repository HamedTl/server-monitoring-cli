package collector

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func ParseMeminfo(r io.Reader) (model.MemoryStats, error) {
	var total, available uint64
	var hasTotal, hasAvailable bool

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())

		if len(fields) == 0 {
			continue
		}

		if fields[0] != "MemTotal:" &&
			fields[0] != "MemAvailable:" {
			continue
		}

		if len(fields) != 3 || fields[2] != "kB" {
			return model.MemoryStats{},
				fmt.Errorf("invalid meminfo line: %q", scanner.Text())
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)

		if err != nil || value > ^uint64(0)/1024 {
			return model.MemoryStats{},
				fmt.Errorf("invalid meminfo value: %q", fields[1])
		}

		if fields[0] == "MemTotal:" {
			total = value * 1024
			hasTotal = true
		} else {
			available = value * 1024
			hasAvailable = true
		}
	}

	if err := scanner.Err(); err != nil {
		return model.MemoryStats{},
			fmt.Errorf("scan meminfo: %w", err)
	}

	if !hasTotal || !hasAvailable ||
		total == 0 || available > total {
		return model.MemoryStats{},
			fmt.Errorf("missing or inconsistent MemTotal/MemAvailable")
	}

	used := total - available

	return model.MemoryStats{
		TotalBytes:     total,
		UsedBytes:      used,
		AvailableBytes: available,
		UsagePercent:   float64(used) / float64(total) * 100,
	}, nil
}

func ReadMemory() (model.MemoryStats, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return model.MemoryStats{},
			fmt.Errorf("open /proc/meminfo: %w", err)
	}
	defer f.Close()

	return ParseMeminfo(f)
}
