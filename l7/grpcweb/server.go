package grpcweb

import (
	"fmt"
	"net"
	"net/http"

	"github.com/212clab/315-protocol-deep-dive/l7/grpc/pb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
)

// StartServer runs a gRPC server wrapped with grpc-web HTTP handler.
// The grpc-web wrapper translates browser HTTP/1.1 requests into gRPC calls.
// This allows browsers to call gRPC services and inspect traffic in DevTools.
func StartServer(p *output.Printer, grpcAddr, httpAddr, staticDir string) (net.Listener, *grpc.Server, net.Listener, error) {
	// 1. Start native gRPC server
	grpcLn, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("grpc listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterEchoServiceServer(grpcServer, &echoServer{p: p})

	p.Log(output.PhaseInfo, "L7", "gRPC", fmt.Sprintf("Native gRPC server on %s", grpcAddr))

	go grpcServer.Serve(grpcLn)

	// 2. Wrap with grpc-web for browser access
	wrappedGrpc := grpcweb.WrapServer(grpcServer,
		grpcweb.WithOriginFunc(func(origin string) bool { return true }),
		grpcweb.WithWebsockets(true),
		grpcweb.WithWebsocketOriginFunc(func(req *http.Request) bool { return true }),
	)

	// 3. HTTP handler: serve static files + grpc-web proxy
	mux := http.NewServeMux()

	// Serve static files for the browser demo
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// If it's a grpc-web request, proxy to gRPC
		if wrappedGrpc.IsGrpcWebRequest(r) || wrappedGrpc.IsAcceptableGrpcCorsRequest(r) || wrappedGrpc.IsGrpcWebSocketRequest(r) {
			p.Log(output.PhaseReceive, "L7", "gRPC-W",
				fmt.Sprintf("grpc-web request: %s %s [Content-Type: %s]",
					r.Method, r.URL.Path, r.Header.Get("Content-Type")))
			p.Log(output.PhaseInfo, "L7", "gRPC-W",
				"Browser -> HTTP/1.1 -> grpc-web wrapper -> gRPC server")

			wrappedGrpc.ServeHTTP(w, r)

			p.Log(output.PhaseSend, "L7", "gRPC-W",
				fmt.Sprintf("grpc-web response sent for %s", r.URL.Path))
			return
		}

		// Otherwise serve the demo page
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, staticDir+"/index.html")
			return
		}

		http.NotFound(w, r)
	})

	httpLn, err := net.Listen("tcp", httpAddr)
	if err != nil {
		grpcLn.Close()
		return nil, nil, nil, fmt.Errorf("http listen: %w", err)
	}

	p.Log(output.PhaseInfo, "L7", "gRPC-W",
		fmt.Sprintf("grpc-web HTTP proxy on %s (open in browser + DevTools)", httpAddr))
	p.Log(output.PhaseInfo, "L7", "gRPC-W",
		"Architecture: Browser --[HTTP/1.1 grpc-web]--> Go wrapper --[native gRPC]--> gRPC server")

	go http.Serve(httpLn, mux)

	return grpcLn, grpcServer, httpLn, nil
}
