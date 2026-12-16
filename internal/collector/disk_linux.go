package collector

import (
	"fmt"
	"syscall"

	"github.com/HamedTl/server-monitoring-cli/internal/model"
)

func ReadDisk(path string) (model.DiskStats, error) {
	var fs syscall.Statfs_t

	if err := syscall.Statfs(path, &fs); err != nil {
		return model.DiskStats{},
			fmt.Errorf("statfs %q: %w", path, err)
	}

	if fs.Bsize <= 0 ||
		fs.Blocks == 0 ||
		fs.Bfree > fs.Blocks ||
		fs.Bavail > fs.Bfree {
		return model.DiskStats{},
			fmt.Errorf("invalid filesystem counters for %q", path)
	}

	blockSize := uint64(fs.Bsize)
	if fs.Blocks > ^uint64(0)/blockSize {
		return model.DiskStats{},
			fmt.Errorf("filesystem size overflows uint64")
	}

	total := fs.Blocks * blockSize
	used := (fs.Blocks - fs.Bfree) * blockSize
	available := fs.Bavail * blockSize

	denominator := used + available

	var usage float64

	if denominator > 0 {
		usage = float64(used) / float64(denominator) * 100
	}

	return model.DiskStats{
		Path:           path,
		TotalBytes:     total,
		UsedBytes:      used,
		AvailableBytes: available,
		UsagePercent:   usage,
	}, nil
}
