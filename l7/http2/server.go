package http2

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// StartServer runs an HTTP/2 server with TLS on addr.
// Demonstrates: TLS+ALPN negotiation, binary framing, multiplexing, header compression.
// Returns the listener for shutdown.
func StartServer(p *output.Printer, addr string) (net.Listener, *http.Server, error) {
	cert, _, err := GenerateSelfSignedCert()
	if err != nil {
		return nil, nil, fmt.Errorf("generate cert: %w", err)
	}

	mux := http.NewServeMux()
	requestCount := 0

	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		reqNum := requestCount

		p.Log(output.PhaseReceive, "L7", "HTTP2", fmt.Sprintf("Request #%d: %s %s %s", reqNum, r.Method, r.URL.Path, r.Proto))

		// Log headers with size comparison
		p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("── Request #%d Headers (HPACK compressed) ──", reqNum))
		rawHeaderSize := 0
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			for _, v := range r.Header[k] {
				line := fmt.Sprintf("%s: %s", k, v)
				rawHeaderSize += len(line) + 2
				p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("  %s", line))
			}
		}

		// In HTTP/2, headers are HPACK compressed (typically 30-50% smaller)
		estimatedCompressed := rawHeaderSize * 60 / 100 // rough estimate
		if reqNum > 1 {
			estimatedCompressed = rawHeaderSize * 30 / 100 // subsequent requests benefit from dynamic table
		}
		p.Log(output.PhaseInfo, "L7", "HTTP2",
			fmt.Sprintf("  Raw: %d bytes → HPACK est: ~%d bytes (%.0f%% compression)",
				rawHeaderSize, estimatedCompressed,
				(1-float64(estimatedCompressed)/float64(rawHeaderSize))*100))

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read error", 500)
			return
		}
		p.Log(output.PhaseReceive, "L7", "HTTP2", fmt.Sprintf("Body: %d bytes (binary DATA frame)", len(body)))

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Protocol", "HTTP/2")
		w.Header().Set("X-Stream-Id", fmt.Sprintf("stream-%d", reqNum))
		w.Write(body)

		p.Log(output.PhaseSend, "L7", "HTTP2", fmt.Sprintf("Response #%d: 200 OK, %d bytes (HEADERS + DATA frames)", reqNum, len(body)))
	})

	// Browser-friendly info page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<html><body>
<h1>HTTP/2 Protocol Demo Server</h1>
<p>Protocol: %s</p>
<p>TLS: %s</p>
<p>Try: <a href="/echo">/echo</a> (POST with body)</p>
<p>Open DevTools Network tab → Protocol column shows "h2"</p>
<p>Notice: Single connection, multiplexed streams, HPACK header compression</p>
</body></html>`, r.Proto, r.TLS.NegotiatedProtocol)
	})

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"h2", "http/1.1"}, // prefer h2
	}

	server := &http.Server{
		Addr:      addr,
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	ln, err := tls.Listen("tcp", addr, tlsConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("http2 listen: %w", err)
	}

	p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("Server listening on %s (HTTP/2 + TLS, ALPN: h2)", addr))

	go server.Serve(ln)

	return ln, server, nil
}
