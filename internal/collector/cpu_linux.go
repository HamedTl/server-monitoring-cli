package collector

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type CPUSample struct {
	Total uint64
	Idle  uint64
}

func ParseCPUSample(r io.Reader) (CPUSample, error) {
	scanner := bufio.NewScanner(r)

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return CPUSample{},
				fmt.Errorf("read cpu line: %w", err)
		}

		return CPUSample{},
			fmt.Errorf("empty /proc/stat")
	}

	fields := strings.Fields(scanner.Text())

	if len(fields) < 5 || fields[0] != "cpu" {
		return CPUSample{},
			fmt.Errorf("invalid aggregate cpu line")
	}

	count := len(fields) - 1

	if count > 8 {
		count = 8
	}

	var sample CPUSample

	for i := 0; i < count; i++ {
		v, err := strconv.ParseUint(
			fields[i+1], 10, 64,
		)

		if err != nil || v > ^uint64(0)-sample.Total {
			return CPUSample{},
				fmt.Errorf("invalid cpu counter: %q",
					fields[i+1])
		}

		sample.Total += v

		if i == 3 || i == 4 {
			sample.Idle += v
		}
	}

	return sample, nil
}

func ReadCPUSample() (CPUSample, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return CPUSample{},
			fmt.Errorf("open /proc/stat: %w", err)
	}
	defer f.Close()

	return ParseCPUSample(f)
}

func CPUUsage(before CPUSample, after CPUSample) (float64, error) {
	if after.Total <= before.Total ||
		after.Idle < before.Idle {
		return 0,
			fmt.Errorf(
				"cpu counters did not increase consistently",
			)
	}

	deltaTotal := after.Total - before.Total
	deltaIdle := after.Idle - before.Idle

	if deltaIdle > deltaTotal {
		return 0,
			fmt.Errorf("idle delta exceeds total delta")
	}

	return float64(deltaTotal-deltaIdle) /
		float64(deltaTotal) * 100, nil
}

func MeasureCPU(ctx context.Context, interval time.Duration) (model.CPUStats, error) {
	if interval <= 0 {
		return model.CPUStats{},
			fmt.Errorf("cpu sample interval must be positive")
	}

	before, err := ReadCPUSample()
	if err != nil {
		return model.CPUStats{}, err
	}

	timer := time.NewTimer(interval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return model.CPUStats{}, ctx.Err()

	case <-timer.C:
	}

	after, err := ReadCPUSample()
	if err != nil {
		return model.CPUStats{}, err
	}

	usage, err := CPUUsage(before, after)
	if err != nil {
		return model.CPUStats{}, err
	}

	return model.CPUStats{
		UsagePercent: usage,
		LogicalCPUs:  runtime.NumCPU(),
	}, nil
}
