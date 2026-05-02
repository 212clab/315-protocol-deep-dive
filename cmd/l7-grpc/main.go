package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	grpcDemo "github.com/212clab/315-protocol-deep-dive/l7/grpc"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9013", "server address")
	mode := flag.String("mode", "both", "server|client|both")
	size := flag.Int("size", payload.Medium, "payload size in bytes")
	flag.Parse()

	p := output.New()
	p.Section("L7 / gRPC — Protobuf over HTTP/2, Streaming")

	switch *mode {
	case "server":
		ln, s, err := grpcDemo.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		defer s.GracefulStop()
		fmt.Printf("gRPC server running on %s\n", *addr)
		fmt.Println("Press Ctrl+C to stop...")
		select {}

	case "client":
		data := payload.Generate(*size)
		if _, err := grpcDemo.RunClient(p, *addr, data); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	case "both":
		ln, s, err := grpcDemo.StartServer(p, *addr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer ln.Close()
		defer s.GracefulStop()
		time.Sleep(50 * time.Millisecond)

		data := payload.Generate(*size)
		if _, err := grpcDemo.RunClient(p, *addr, data); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown mode: %s (use server|client|both)\n", *mode)
		os.Exit(1)
	}
}
