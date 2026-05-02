package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	grpcweb "github.com/212clab/315-protocol-deep-dive/l7/grpcweb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

func main() {
	grpcAddr := flag.String("grpc-addr", "127.0.0.1:9013", "native gRPC server address")
	httpAddr := flag.String("http-addr", "127.0.0.1:9014", "grpc-web HTTP proxy address")
	flag.Parse()

	p := output.New()
	p.Section("L7 / gRPC-Web — Browser-accessible gRPC via HTTP/1.1 proxy")

	staticDir := findStaticDir()
	if staticDir == "" {
		fmt.Fprintf(os.Stderr, "Error: cannot find l7/grpcweb/static/ directory\n")
		os.Exit(1)
	}

	grpcLn, grpcServer, httpLn, err := grpcweb.StartServer(p, *grpcAddr, *httpAddr, staticDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer grpcLn.Close()
	defer grpcServer.GracefulStop()
	defer httpLn.Close()

	fmt.Printf("\ngRPC server:  %s (native)\n", *grpcAddr)
	fmt.Printf("gRPC-Web:     http://%s (open in browser + DevTools)\n", *httpAddr)
	fmt.Println("\nPress Ctrl+C to stop...")
	select {}
}

func findStaticDir() string {
	candidates := []string{
		"l7/grpcweb/static",
		"../l7/grpcweb/static",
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
