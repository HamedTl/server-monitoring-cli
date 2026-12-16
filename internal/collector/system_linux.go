package collector

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func ReadSystem() (model.SystemStats, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return model.SystemStats{},
			fmt.Errorf("read hostname: %w", err)
	}

	uptimeData, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return model.SystemStats{},
			fmt.Errorf("read /proc/uptime: %w", err)
	}

	uptimeFields := strings.Fields(string(uptimeData))
	if len(uptimeFields) < 1 {
		return model.SystemStats{},
			fmt.Errorf("invalid /proc/uptime format")
	}

	uptime, err := strconv.ParseFloat(uptimeFields[0], 64)
	if err != nil ||
		math.IsNaN(uptime) ||
		math.IsInf(uptime, 0) ||
		uptime < 0 {
		return model.SystemStats{},
			fmt.Errorf("invalid uptime value: %q", uptimeFields[0])
	}

	loadData, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return model.SystemStats{},
			fmt.Errorf("read /proc/loadavg: %w", err)
	}

	loadFields := strings.Fields(string(loadData))
	if len(loadFields) < 3 {
		return model.SystemStats{},
			fmt.Errorf("invalid /proc/loadavg format")
	}

	var loads [3]float64

	for i := 0; i < 3; i++ {
		loads[i], err = strconv.ParseFloat(loadFields[i], 64)

		if err != nil ||
			math.IsNaN(loads[i]) ||
			math.IsInf(loads[i], 0) ||
			loads[i] < 0 {
			return model.SystemStats{},
				fmt.Errorf("invalid load average: %q",
					loadFields[i])
		}
	}

	return model.SystemStats{
		Hostname:      hostname,
		UptimeSeconds: uptime,
		LoadAverage:   loads,
	}, nil
}
