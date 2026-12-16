package collector

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type NetworkCounters struct {
	RXBytes uint64
	TXBytes uint64
}

func ParseNetwork(
	r io.Reader,
) (map[string]NetworkCounters, error) {
	scanner := bufio.NewScanner(r)

	result := make(map[string]NetworkCounters)

	lineNumber := 0

	for scanner.Scan() {
		lineNumber++

		if lineNumber <= 2 {
			continue
		}

		line := scanner.Text()

		colon := strings.LastIndex(line, ":")
		if colon < 0 {
			return nil, fmt.Errorf(
				"network line %d: missing colon",
				lineNumber,
			)
		}

		name := strings.TrimSpace(line[:colon])

		fields := strings.Fields(line[colon+1:])

		if name == "" || len(fields) != 16 {
			return nil, fmt.Errorf(
				"network line %d: invalid columns",
				lineNumber,
			)
		}

		if _, exists := result[name]; exists {
			return nil, fmt.Errorf(
				"duplicate network interface %q",
				name,
			)
		}

		rx, err := strconv.ParseUint(
			fields[0], 10, 64,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"interface %s: invalid RX bytes: %w",
				name, err,
			)
		}

		tx, err := strconv.ParseUint(
			fields[8], 10, 64,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"interface %s: invalid TX bytes: %w",
				name, err,
			)
		}

		result[name] = NetworkCounters{
			RXBytes: rx,
			TXBytes: tx,
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf(
			"scan /proc/net/dev: %w", err,
		)
	}

	if lineNumber < 2 {
		return nil, fmt.Errorf(
			"/proc/net/dev is missing headers",
		)
	}

	return result, nil
}

func ReadNetworkCounters() (
	map[string]NetworkCounters,
	error,
) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return nil, fmt.Errorf(
			"open /proc/net/dev: %w", err,
		)
	}
	defer f.Close()

	return ParseNetwork(f)
}

func NetworkRates(
	before map[string]NetworkCounters,
	after map[string]NetworkCounters,
	elapsed time.Duration,
	iface string,
) ([]model.NetworkStats, error) {
	if elapsed <= 0 {
		return nil, fmt.Errorf(
			"network sample duration must be positive",
		)
	}

	seconds := elapsed.Seconds()

	result := make([]model.NetworkStats, 0, len(after))

	for name, next := range after {
		if iface != "" && name != iface {
			continue
		}

		previous, exists := before[name]
		if !exists {
			continue
		}

		stat := model.NetworkStats{
			Interface: name,
			RXBytes:   next.RXBytes,
			TXBytes:   next.TXBytes,
		}

		if next.RXBytes >= previous.RXBytes {
			stat.RXBytesPerSecond =
				float64(next.RXBytes-previous.RXBytes) /
					seconds
		}

		if next.TXBytes >= previous.TXBytes {
			stat.TXBytesPerSecond =
				float64(next.TXBytes-previous.TXBytes) /
					seconds
		}

		result = append(result, stat)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Interface < result[j].Interface
	})

	if iface != "" && len(result) == 0 {
		return nil, fmt.Errorf(
			"interface %q not present in both samples",
			iface,
		)
	}

	return result, nil
}

func MeasureNetwork(
	ctx context.Context,
	interval time.Duration,
	iface string,
) ([]model.NetworkStats, error) {
	if interval <= 0 {
		return nil, fmt.Errorf(
			"network interval must be positive",
		)
	}

	before, err := ReadNetworkCounters()
	if err != nil {
		return nil, err
	}

	start := time.Now()

	timer := time.NewTimer(interval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()

	case <-timer.C:
	}

	after, err := ReadNetworkCounters()
	if err != nil {
		return nil, err
	}

	return NetworkRates(
		before,
		after,
		time.Since(start),
		iface,
	)
}
