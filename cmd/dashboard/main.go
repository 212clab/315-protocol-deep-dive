package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/212clab/315-protocol-deep-dive/dashboard"
)

func main() {
	addr := flag.String("addr", ":8080", "dashboard listen address")
	results := flag.String("results", "results.json", "benchmark results JSON file")
	flag.Parse()

	// Find static directory relative to working dir or binary
	staticDir := findStaticDir()
	if staticDir == "" {
		fmt.Fprintf(os.Stderr, "Error: cannot find dashboard/static/ directory\n")
		os.Exit(1)
	}

	fmt.Printf("Static dir: %s\n", staticDir)
	fmt.Printf("Results file: %s\n", *results)

	if err := dashboard.StartDashboard(*addr, staticDir, *results); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func findStaticDir() string {
	// Try relative paths from working directory
	candidates := []string{
		"dashboard/static",
		"../dashboard/static",
	}

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if info, err := os.Stat(abs); err == nil && info.IsDir() {
			return abs
		}
	}

	return ""
}
