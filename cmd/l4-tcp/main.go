package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l4/tcp"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9001", "server address")
	mode := flag.String("mode", "both", "server|client|both")
	size := flag.Int("size", payload.Medium, "payload size in bytes")
	flag.Parse()

	p := output.New()
	p.Section("L4 / TCP — 3-way Handshake, Ordered Delivery, Flow Control")

	switch *mode {
	case "server":
		ln, err := tcp.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		fmt.Println("Press Ctrl+C to stop...")
		select {}

	case "client":
		data := payload.Generate(*size)
		if _, err := tcp.RunClient(p, *addr, data); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "both":
		ln, err := tcp.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		time.Sleep(50 * time.Millisecond) // wait for server ready

		data := payload.Generate(*size)
		if _, err := tcp.RunClient(p, *addr, data); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s (use server|client|both)\n", *mode)
		os.Exit(1)
	}
}
