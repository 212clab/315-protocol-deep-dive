package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l7/http1"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9011", "server address")
	mode := flag.String("mode", "both", "server|client|both")
	size := flag.Int("size", payload.Medium, "payload size in bytes")
	count := flag.Int("count", 5, "number of requests per phase")
	flag.Parse()

	p := output.New()
	p.Section("L7 / HTTP/1.1 — Text Headers, No Multiplexing")

	switch *mode {
	case "server":
		ln, _, err := http1.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		fmt.Printf("HTTP/1.1 server running on http://%s\n", *addr)
		fmt.Println("Open in browser to inspect with DevTools. Press Ctrl+C to stop...")
		select {}

	case "client":
		data := payload.Generate(*size)
		baseURL := fmt.Sprintf("http://%s", *addr)
		if _, err := http1.RunClient(p, baseURL, data, *count); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "both":
		ln, _, err := http1.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		time.Sleep(50 * time.Millisecond)

		data := payload.Generate(*size)
		baseURL := fmt.Sprintf("http://%s", *addr)
		if _, err := http1.RunClient(p, baseURL, data, *count); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s (use server|client|both)\n", *mode)
		os.Exit(1)
	}
}
