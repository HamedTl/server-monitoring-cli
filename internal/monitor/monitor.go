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

type Options struct {
	Path      string
	Interface string
}

func New() *Monitor {
	return &Monitor{}
}

func (m *Monitor) Collect(
	ctx context.Context,
	path string,
) (model.Snapshot, error) {
	return m.CollectWithOptions(
		ctx,
		Options{Path: path},
	)
}

func (m *Monitor) CollectWithOptions(
	ctx context.Context,
	opts Options,
) (model.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.Snapshot{}, err
	}

	beforeCPU, err := collector.ReadCPUSample()
	if err != nil {
		return model.Snapshot{}, err
	}

	beforeNet, err := collector.ReadNetworkCounters()
	if err != nil {
		return model.Snapshot{}, err
	}

	start := time.Now()

	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return model.Snapshot{}, ctx.Err()

	case <-timer.C:
	}

	afterCPU, err := collector.ReadCPUSample()
	if err != nil {
		return model.Snapshot{}, err
	}

	afterNet, err := collector.ReadNetworkCounters()
	if err != nil {
		return model.Snapshot{}, err
	}

	return m.snapshot(
		ctx,
		opts,
		beforeCPU,
		afterCPU,
		beforeNet,
		afterNet,
		time.Since(start),
	)
}

func (m *Monitor) snapshot(
	ctx context.Context,
	opts Options,
	beforeCPU collector.CPUSample,
	afterCPU collector.CPUSample,
	beforeNet map[string]collector.NetworkCounters,
	afterNet map[string]collector.NetworkCounters,
	elapsed time.Duration,
) (model.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return model.Snapshot{}, err
	}

	usage, err := collector.CPUUsage(
		beforeCPU,
		afterCPU,
	)
	if err != nil {
		return model.Snapshot{}, err
	}

	network, err := collector.NetworkRates(
		beforeNet,
		afterNet,
		elapsed,
		opts.Interface,
	)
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

	disk, err := collector.ReadDisk(opts.Path)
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

		Memory:  memory,
		Disk:    disk,
		Network: network,
	}, nil
}

func (m *Monitor) Watch(
	ctx context.Context,
	path string,
	interval time.Duration,
	emit func(model.Snapshot) error,
) error {
	return m.WatchWithOptions(
		ctx,
		Options{Path: path},
		interval,
		emit,
	)
}

func (m *Monitor) WatchWithOptions(
	ctx context.Context,
	opts Options,
	interval time.Duration,
	emit func(model.Snapshot) error,
) error {
	if interval <= 0 {
		return fmt.Errorf(
			"watch interval must be positive",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil
	}

	beforeCPU, err := collector.ReadCPUSample()
	if err != nil {
		return err
	}

	beforeNet, err := collector.ReadNetworkCounters()
	if err != nil {
		return err
	}

	start := time.Now()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-ticker.C:
			afterCPU, err := collector.ReadCPUSample()
			if err != nil {
				return err
			}

			afterNet, err :=
				collector.ReadNetworkCounters()

			if err != nil {
				return err
			}

			snapshot, err := m.snapshot(
				ctx,
				opts,
				beforeCPU,
				afterCPU,
				beforeNet,
				afterNet,
				time.Since(start),
			)

			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				return err
			}

			beforeCPU = afterCPU
			beforeNet = afterNet
			start = time.Now()

			if err := emit(snapshot); err != nil {
				return err
			}
		}
	}
}
