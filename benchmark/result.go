package benchmark

import (
	"runtime"
	"sort"
	"time"
)

// ProtocolResult holds benchmark results for one protocol
type ProtocolResult struct {
	Protocol     string  `json:"protocol"`
	Layer        string  `json:"layer"`
	PayloadSize  int     `json:"payload_size"`
	Iterations   int     `json:"iterations"`
	TotalTimeNs  int64   `json:"total_time_ns"`
	AvgLatencyNs int64   `json:"avg_latency_ns"`
	P50LatencyNs int64   `json:"p50_latency_ns"`
	P99LatencyNs int64   `json:"p99_latency_ns"`
	ThroughputMB float64 `json:"throughput_mbps"`
	ConnSetupNs  int64   `json:"conn_setup_avg_ns"`
	Errors       int     `json:"errors"`
}

// SystemInfo holds info about the machine running the benchmark
type SystemInfo struct {
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	NumCPU   int    `json:"num_cpu"`
	GoVer    string `json:"go_version"`
}

// BenchmarkReport is the full report for one benchmark run
type BenchmarkReport struct {
	Timestamp time.Time        `json:"timestamp"`
	System    SystemInfo       `json:"system"`
	Results   []ProtocolResult `json:"results"`
}

// NewSystemInfo returns info about the current system
func NewSystemInfo() SystemInfo {
	return SystemInfo{
		OS:     runtime.GOOS,
		Arch:   runtime.GOARCH,
		NumCPU: runtime.NumCPU(),
		GoVer:  runtime.Version(),
	}
}

// ComputePercentile returns the p-th percentile from a sorted slice of durations
func ComputePercentile(latencies []time.Duration, p float64) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	idx := int(float64(len(sorted)-1) * p / 100.0)
	return sorted[idx]
}
