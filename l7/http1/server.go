package http1

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// StartServer runs an HTTP/1.1-only server on addr.
// Disables HTTP/2 and logs request/response details showing text-based headers.
// Returns the listener for shutdown.
func StartServer(p *output.Printer, addr string) (net.Listener, *http.Server, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		p.Log(output.PhaseReceive, "L7", "HTTP1", fmt.Sprintf("Request: %s %s %s", r.Method, r.URL.Path, r.Proto))

		// Log all headers (text-based, human-readable)
		p.Log(output.PhaseInfo, "L7", "HTTP1", "── Request Headers (text format) ──")
		headerSize := 0
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			for _, v := range r.Header[k] {
				line := fmt.Sprintf("%s: %s", k, v)
				headerSize += len(line) + 2 // +2 for \r\n
				p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("  %s", line))
			}
		}
		p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("  Header size: %d bytes (uncompressed text)", headerSize))

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read error", 500)
			return
		}
		p.Log(output.PhaseReceive, "L7", "HTTP1", fmt.Sprintf("Body: %d bytes", len(body)))

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Protocol", "HTTP/1.1")
		w.Header().Set("X-Echo-Size", fmt.Sprintf("%d", len(body)))
		w.Write(body)

		p.Log(output.PhaseSend, "L7", "HTTP1", fmt.Sprintf("Response: 200 OK, %d bytes", len(body)))
	})

	// Also serve a browser-friendly info page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<html><body>
<h1>HTTP/1.1 Protocol Demo Server</h1>
<p>Protocol: %s</p>
<p>Try: <a href="/echo">/echo</a> (POST with body)</p>
<p>Open DevTools Network tab to inspect headers and connection.</p>
<p>Notice: Text-based headers, no multiplexing, Connection: keep-alive</p>
</body></html>`, r.Proto)
	})

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
		// Explicitly disable HTTP/2
		TLSNextProto: make(map[string]func(*http.Server, *tls.Conn, http.Handler)),
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("http1 listen: %w", err)
	}

	p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("Server listening on %s (HTTP/1.1 only, h2 disabled)", addr))

	go server.Serve(ln)

	return ln, server, nil
}

// FormatHeaders returns a string showing all headers for logging
func FormatHeaders(h http.Header) string {
	var sb strings.Builder
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range h[k] {
			sb.WriteString(fmt.Sprintf("%s: %s\n", k, v))
		}
	}
	return sb.String()
}
