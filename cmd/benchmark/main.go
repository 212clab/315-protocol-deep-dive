package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/212clab/315-protocol-deep-dive/benchmark"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
	"github.com/fatih/color"
)

func main() {
	iterations := flag.Int("iterations", 100, "number of iterations per protocol")
	payloadSize := flag.Int("payload", payload.Medium, "payload size in bytes")
	outputFile := flag.String("output", "results.json", "output JSON file")
	flag.Parse()

	fmt.Println()
	header := color.New(color.FgCyan, color.Bold)
	header.Println("══════════════════════════════════════════════════════")
	header.Println("  Protocol Deep Dive — Benchmark Suite")
	header.Println("══════════════════════════════════════════════════════")
	fmt.Printf("  Iterations: %d | Payload: %d bytes\n\n", *iterations, *payloadSize)

	cfg := benchmark.Config{
		Iterations:  *iterations,
		PayloadSize: *payloadSize,
	}

	report, err := benchmark.Run(cfg, func(protocol string, current, total int) {
		fmt.Printf("  [%d/%d] Benchmarking %s...\n", current, total, protocol)
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print results table
	fmt.Println()
	printTable(report)

	// Write JSON
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outputFile, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", *outputFile, err)
		os.Exit(1)
	}
	fmt.Printf("\n  Results saved to %s\n", *outputFile)
}

func printTable(report *benchmark.BenchmarkReport) {
	bold := color.New(color.FgWhite, color.Bold)
	dim := color.New(color.FgWhite, color.Faint)

	dim.Println("  ┌────────────┬───────┬──────────┬──────────┬──────────┬────────────┬──────────────┐")
	bold.Println("  │ Protocol   │ Layer │ Avg (ms) │ P50 (ms) │ P99 (ms) │ Throughput │ Conn Setup   │")
	dim.Println("  ├────────────┼───────┼──────────┼──────────┼──────────┼────────────┼──────────────┤")

	for _, r := range report.Results {
		avgMs := float64(r.AvgLatencyNs) / 1e6
		p50Ms := float64(r.P50LatencyNs) / 1e6
		p99Ms := float64(r.P99LatencyNs) / 1e6
		connMs := float64(r.ConnSetupNs) / 1e6

		throughput := fmt.Sprintf("%.0f MB/s", r.ThroughputMB)
		connSetup := fmt.Sprintf("%.2fms", connMs)
		if r.ConnSetupNs == 0 {
			connSetup = "N/A"
		}

		fmt.Printf("  │ %-10s │ %-5s │ %8.3f │ %8.3f │ %8.3f │ %10s │ %12s │\n",
			r.Protocol, r.Layer, avgMs, p50Ms, p99Ms, throughput, connSetup)
	}

	dim.Println("  └────────────┴───────┴──────────┴──────────┴──────────┴────────────┴──────────────┘")
}
