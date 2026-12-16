package monitor

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/HamedTl/server-monitoring-cli/internal/collector"
	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

type Monitor struct{}

func New() *Monitor {
	return &Monitor{}
}

func (m *Monitor) Collect(
	ctx context.Context,
	path string,
) (model.Snapshot, error) {
	before, err := collector.ReadCPUSample()
	if err != nil {
		return model.Snapshot{}, err
	}

	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return model.Snapshot{}, ctx.Err()

	case <-timer.C:
	}

	after, err := collector.ReadCPUSample()
	if err != nil {
		return model.Snapshot{}, err
	}

	return m.snapshotFromSamples(
		ctx, path, before, after,
	)
}

func (m *Monitor) snapshotFromSamples(
	ctx context.Context,
	path string,
	before, after collector.CPUSample,
) (model.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.Snapshot{}, err
	}

	usage, err := collector.CPUUsage(before, after)
	if err != nil {
		return model.Snapshot{}, err
	}

	system, err := collector.ReadSystem()
	if err != nil {
		return model.Snapshot{}, err
	}

	memory, err := collector.ReadMemory()
	if err != nil {
		return model.Snapshot{}, err
	}

	disk, err := collector.ReadDisk(path)
	if err != nil {
		return model.Snapshot{}, err
	}

	return model.Snapshot{
		Timestamp:     time.Now().UTC(),
		Hostname:      system.Hostname,
		UptimeSeconds: system.UptimeSeconds,
		LoadAverage:   system.LoadAverage,
		CPU: model.CPUStats{
			UsagePercent: usage,
			LogicalCPUs:  runtime.NumCPU(),
		},
		Memory: memory,
		Disk:   disk,
	}, nil
}

func (m *Monitor) Watch(
	ctx context.Context,
	path string,
	interval time.Duration,
	emit func(model.Snapshot) error,
) error {
	if interval <= 0 {
		return fmt.Errorf("watch interval must be positive")
	}

	before, err := collector.ReadCPUSample()
	if err != nil {
		return err
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-ticker.C:
			after, err := collector.ReadCPUSample()
			if err != nil {
				return err
			}

			snapshot, err := m.snapshotFromSamples(
				ctx, path, before, after,
			)

			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}

			before = after

			if err := emit(snapshot); err != nil {
				return err
			}
		}
	}
}
