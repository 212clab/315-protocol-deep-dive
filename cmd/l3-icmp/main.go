package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	icmpPing "github.com/212clab/315-protocol-deep-dive/l3/icmp"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

func main() {
	target := flag.String("target", "8.8.8.8", "ping target (IP or hostname)")
	count := flag.Int("count", 5, "number of pings")
	timeout := flag.Duration("timeout", 2*time.Second, "per-ping timeout")
	flag.Parse()

	p := output.New()
	p.Section("L3 / ICMP — No Handshake, Raw Echo")

	results, err := icmpPing.Ping(p, *target, *count, *timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print summary
	var totalRTT time.Duration
	success := 0
	for _, r := range results {
		if !r.TimedOut {
			totalRTT += r.RTT
			success++
		}
	}

	fmt.Println()
	if success > 0 {
		avg := totalRTT / time.Duration(success)
		fmt.Printf("--- %s ping statistics ---\n", *target)
		fmt.Printf("%d packets sent, %d received, %.0f%% loss\n",
			*count, success, float64(*count-success)/float64(*count)*100)
		fmt.Printf("avg RTT: %s\n", avg)
	}
}
