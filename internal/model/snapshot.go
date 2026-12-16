package model

import "time"

type CPUStats struct {
	UsagePercent float64 `json:"usage_percent"`
	LogicalCPUs  int     `json:"logical_cpus"`
}

type MemoryStats struct {
	TotalBytes     uint64  `json:"total_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsagePercent   float64 `json:"usage_percent"`
}

type DiskStats struct {
	Path           string  `json:"path"`
	TotalBytes     uint64  `json:"total_bytes"`
	UsedBytes      uint64  `json:"used_bytes"`
	AvailableBytes uint64  `json:"available_bytes"`
	UsagePercent   float64 `json:"usage_percent"`
}

type SystemStats struct {
	Hostname      string     `json:"hostname"`
	UptimeSeconds float64    `json:"uptime_seconds"`
	LoadAverage   [3]float64 `json:"load_average"`
}

type Snapshot struct {
	Timestamp     time.Time   `json:"timestamp"`
	Hostname      string      `json:"hostname"`
	UptimeSeconds float64     `json:"uptime_seconds"`
	LoadAverage   [3]float64  `json:"load_average"`
	CPU           CPUStats    `json:"cpu"`
	Memory        MemoryStats `json:"memory"`
	Disk          DiskStats   `json:"disk"`
}
