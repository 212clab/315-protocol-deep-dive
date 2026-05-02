package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l7/http2"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9012", "server address")
	mode := flag.String("mode", "both", "server|client|both")
	size := flag.Int("size", payload.Medium, "payload size in bytes")
	concurrency := flag.Int("concurrency", 5, "number of concurrent requests")
	flag.Parse()

	p := output.New()
	p.Section("L7 / HTTP/2 — TLS, Binary Framing, Multiplexing, HPACK")

	switch *mode {
	case "server":
		ln, _, err := http2.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		fmt.Printf("HTTP/2 server running on https://%s\n", *addr)
		fmt.Println("Open in browser (accept self-signed cert) to inspect with DevTools.")
		fmt.Println("Press Ctrl+C to stop...")
		select {}

	case "client":
		data := payload.Generate(*size)
		baseURL := fmt.Sprintf("https://%s", *addr)
		if _, err := http2.RunClient(p, baseURL, data, *concurrency); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "both":
		ln, _, err := http2.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		time.Sleep(50 * time.Millisecond)

		data := payload.Generate(*size)
		baseURL := fmt.Sprintf("https://%s", *addr)
		if _, err := http2.RunClient(p, baseURL, data, *concurrency); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s (use server|client|both)\n", *mode)
		os.Exit(1)
	}
}
