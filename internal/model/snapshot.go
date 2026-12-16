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

type NetworkStats struct {
	Interface        string  `json:"interface"`
	RXBytes          uint64  `json:"rx_bytes"`
	TXBytes          uint64  `json:"tx_bytes"`
	RXBytesPerSecond float64 `json:"rx_bytes_per_second"`
	TXBytesPerSecond float64 `json:"tx_bytes_per_second"`
}

type ProcessStats struct {
	PID        int     `json:"pid"`
	Name       string  `json:"name"`
	CPUPercent float64 `json:"cpu_percent"`
	RSSBytes   uint64  `json:"rss_bytes"`
}

type Alert struct {
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Message   string  `json:"message"`
}

type CheckResult struct {
	Type       string  `json:"type"`
	Target     string  `json:"target"`
	OK         bool    `json:"ok"`
	LatencyMS  float64 `json:"latency_ms"`
	StatusCode int     `json:"status_code,omitempty"`
	Error      string  `json:"error,omitempty"`
}

type Snapshot struct {
	Timestamp     time.Time      `json:"timestamp"`
	Hostname      string         `json:"hostname"`
	UptimeSeconds float64        `json:"uptime_seconds"`
	LoadAverage   [3]float64     `json:"load_average"`
	CPU           CPUStats       `json:"cpu"`
	Memory        MemoryStats    `json:"memory"`
	Disk          DiskStats      `json:"disk"`
	Network       []NetworkStats `json:"network"`
	Alerts        []Alert        `json:"alerts,omitempty"`
}
