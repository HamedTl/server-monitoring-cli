package collector

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type ProcessSample struct {
	PID        int
	Name       string
	CPUJiffies uint64
	StartTime  uint64
	RSSBytes   uint64
}

func ParseProcessStat(
	data string,
) (ProcessSample, error) {
	first := strings.IndexByte(data, '(')
	last := strings.LastIndex(data, ") ")

	if first < 0 || last < first {
		return ProcessSample{},
			fmt.Errorf("invalid /proc/PID/stat format")
	}

	pid, err := strconv.Atoi(
		strings.TrimSpace(data[:first]),
	)
	if err != nil || pid <= 0 {
		return ProcessSample{},
			fmt.Errorf("invalid process PID")
	}

	fields := strings.Fields(data[last+2:])

	if len(fields) < 20 {
		return ProcessSample{},
			fmt.Errorf("incomplete process stat")
	}

	utime, err := strconv.ParseUint(
		fields[11], 10, 64,
	)
	if err != nil {
		return ProcessSample{},
			fmt.Errorf("invalid utime: %w", err)
	}

	stime, err := strconv.ParseUint(
		fields[12], 10, 64,
	)
	if err != nil {
		return ProcessSample{},
			fmt.Errorf("invalid stime: %w", err)
	}

	if stime > ^uint64(0)-utime {
		return ProcessSample{},
			fmt.Errorf("process CPU counter overflow")
	}

	starttime, err := strconv.ParseUint(
		fields[19], 10, 64,
	)
	if err != nil {
		return ProcessSample{},
			fmt.Errorf("invalid starttime: %w", err)
	}

	return ProcessSample{
		PID:        pid,
		Name:       data[first+1 : last],
		CPUJiffies: utime + stime,
		StartTime:  starttime,
	}, nil
}

func ParseProcessRSS(
	status string,
) (uint64, error) {
	for _, line := range strings.Split(status, "\n") {
		if !strings.HasPrefix(line, "VmRSS:") {
			continue
		}

		fields := strings.Fields(
			strings.TrimPrefix(line, "VmRSS:"),
		)

		if len(fields) != 2 || fields[1] != "kB" {
			return 0, fmt.Errorf("invalid VmRSS")
		}

		kb, err := strconv.ParseUint(
			fields[0], 10, 64,
		)

		if err != nil || kb > ^uint64(0)/1024 {
			return 0, fmt.Errorf(
				"invalid VmRSS value",
			)
		}

		return kb * 1024, nil
	}

	return 0, nil
}

func ReadProcesses() (
	map[int]ProcessSample,
	error,
) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf(
			"read /proc: %w", err,
		)
	}

	result := make(map[int]ProcessSample)

	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())

		if err != nil ||
			pid <= 0 ||
			!entry.IsDir() {
			continue
		}

		statPath := fmt.Sprintf(
			"/proc/%d/stat", pid,
		)

		statBytes, err := os.ReadFile(statPath)
		if err != nil {
			continue
		}

		sample, err := ParseProcessStat(
			string(statBytes),
		)
		if err != nil {
			continue
		}

		statusPath := fmt.Sprintf(
			"/proc/%d/status", pid,
		)

		status, err := os.ReadFile(statusPath)
		if err != nil {
			continue
		}

		sample.RSSBytes, err = ParseProcessRSS(
			string(status),
		)
		if err != nil {
			continue
		}

		result[pid] = sample
	}

	return result, nil
}

func ProcessUsage(
	before map[int]ProcessSample,
	after map[int]ProcessSample,
	cpuDelta uint64,
	logicalCPUs int,
	sortBy string,
	limit int,
) ([]model.ProcessStats, error) {
	if cpuDelta == 0 ||
		logicalCPUs <= 0 ||
		limit <= 0 {
		return nil, fmt.Errorf(
			"invalid process sampling settings",
		)
	}

	if sortBy != "cpu" && sortBy != "memory" {
		return nil, fmt.Errorf(
			"sort must be cpu or memory",
		)
	}

	result := make(
		[]model.ProcessStats,
		0,
		len(after),
	)

	for pid, curr := range after {
		p := model.ProcessStats{
			PID:      pid,
			Name:     curr.Name,
			RSSBytes: curr.RSSBytes,
		}

		prev, ok := before[pid]

		if ok &&
			prev.StartTime == curr.StartTime &&
			curr.CPUJiffies >= prev.CPUJiffies {

			deltaProcess :=
				curr.CPUJiffies - prev.CPUJiffies

			p.CPUPercent =
				float64(deltaProcess) /
					float64(cpuDelta) *
					float64(logicalCPUs) *
					100
		}

		result = append(result, p)
	}

	sort.Slice(result, func(i, j int) bool {
		if sortBy == "cpu" {
			if result[i].CPUPercent != result[j].CPUPercent {
				return result[i].CPUPercent >
					result[j].CPUPercent
			}
		} else if result[i].RSSBytes !=
			result[j].RSSBytes {

			return result[i].RSSBytes >
				result[j].RSSBytes
		}

		return result[i].PID < result[j].PID
	})

	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func MeasureProcesses(
	ctx context.Context,
	interval time.Duration,
	sortBy string,
	limit int,
) ([]model.ProcessStats, error) {
	if interval <= 0 {
		return nil, fmt.Errorf(
			"process sample interval must be positive",
		)
	}

	if limit <= 0 || limit > 1000 {
		return nil, fmt.Errorf(
			"limit must be 1..1000",
		)
	}

	if sortBy != "cpu" && sortBy != "memory" {
		return nil, fmt.Errorf(
			"sort must be cpu or memory",
		)
	}

	cpuBefore, err := ReadCPUSample()
	if err != nil {
		return nil, err
	}

	before, err := ReadProcesses()
	if err != nil {
		return nil, err
	}

	timer := time.NewTimer(interval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()

	case <-timer.C:
	}

	cpuAfter, err := ReadCPUSample()
	if err != nil {
		return nil, err
	}

	after, err := ReadProcesses()
	if err != nil {
		return nil, err
	}

	if cpuAfter.Total <= cpuBefore.Total {
		return nil, fmt.Errorf(
			"system CPU counter did not increase",
		)
	}

	return ProcessUsage(
		before,
		after,
		cpuAfter.Total-cpuBefore.Total,
		runtime.NumCPU(),
		sortBy,
		limit,
	)
}
