package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l4/udp"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9002", "server address")
	mode := flag.String("mode", "both", "server|client|both")
	size := flag.Int("size", payload.Medium, "payload size in bytes")
	count := flag.Int("count", 10, "number of datagrams to send")
	flag.Parse()

	p := output.New()
	p.Section("L4 / UDP — Connectionless, Unordered, Fast")

	switch *mode {
	case "server":
		conn, err := udp.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer conn.Close()
		fmt.Println("Press Ctrl+C to stop...")
		select {}

	case "client":
		data := payload.Generate(*size)
		if _, err := udp.RunClient(p, *addr, data, *count); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "both":
		conn, err := udp.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer conn.Close()
		time.Sleep(50 * time.Millisecond)

		data := payload.Generate(*size)
		if _, err := udp.RunClient(p, *addr, data, *count); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s (use server|client|both)\n", *mode)
		os.Exit(1)
	}
}
