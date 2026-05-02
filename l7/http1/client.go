package http1

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// RunClient makes HTTP/1.1 requests to the server.
// Demonstrates: text headers, one request per connection vs keep-alive.
func RunClient(p *output.Printer, baseURL string, payload []byte, count int) (*output.Stats, error) {
	totalStart := time.Now()

	// --- Phase 1: No keep-alive (new connection per request) ---
	p.Log(output.PhaseInfo, "L7", "HTTP1", "── Phase 1: DisableKeepAlives=true (new conn per request) ──")

	noKeepAlive := &http.Transport{
		DisableKeepAlives: true,
	}
	client1 := &http.Client{Transport: noKeepAlive}

	connStart := time.Now()
	for i := 1; i <= count; i++ {
		reqStart := time.Now()
		resp, err := client1.Post(baseURL+"/echo", "application/octet-stream", bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("http1 request: %w", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		rtt := time.Since(reqStart)

		p.Log(output.PhaseSend, "L7", "HTTP1", fmt.Sprintf("Request #%d: POST /echo (%d bytes)", i, len(payload)))
		p.Log(output.PhaseReceive, "L7", "HTTP1", fmt.Sprintf("Response #%d: %s, %d bytes, RTT=%s (new connection)", i, resp.Proto, len(body), rtt))

		if i == 1 {
			// Show response headers on first request
			p.Log(output.PhaseInfo, "L7", "HTTP1", "── Response Headers ──")
			keys := make([]string, 0, len(resp.Header))
			for k := range resp.Header {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				for _, v := range resp.Header[k] {
					p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("  %s: %s", k, v))
				}
			}
		}
	}
	noKeepAliveTime := time.Since(connStart)
	p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("Phase 1 total: %s (%d connections created)", noKeepAliveTime, count))

	// --- Phase 2: With keep-alive (connection reuse) ---
	p.Log(output.PhaseInfo, "L7", "HTTP1", "── Phase 2: Keep-Alive=true (connection reuse) ──")

	client2 := &http.Client{
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 1,
		},
	}

	connStart = time.Now()
	for i := 1; i <= count; i++ {
		reqStart := time.Now()
		resp, err := client2.Post(baseURL+"/echo", "application/octet-stream", bytes.NewReader(payload))
		if err != nil {
			return nil, fmt.Errorf("http1 request: %w", err)
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
		rtt := time.Since(reqStart)

		connStatus := "reused"
		if i == 1 {
			connStatus = "new"
		}
		p.Log(output.PhaseSend, "L7", "HTTP1", fmt.Sprintf("Request #%d: POST /echo (%d bytes)", i, len(payload)))
		p.Log(output.PhaseReceive, "L7", "HTTP1", fmt.Sprintf("Response #%d: %s, RTT=%s (conn %s)", i, resp.Proto, rtt, connStatus))
	}
	keepAliveTime := time.Since(connStart)
	p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("Phase 2 total: %s (1 connection reused)", keepAliveTime))
	p.Log(output.PhaseInfo, "L7", "HTTP1", fmt.Sprintf("Keep-Alive speedup: %.1fx faster", float64(noKeepAliveTime)/float64(keepAliveTime)))

	totalTime := time.Since(totalStart)

	stats := &output.Stats{
		Protocol:      "HTTP/1.1",
		Layer:         "L7",
		TotalTime:     totalTime,
		ConnSetup:     noKeepAliveTime - keepAliveTime, // approximate overhead of new conns
		DataTransfer:  keepAliveTime,
		BytesSent:     len(payload) * count * 2,
		BytesReceived: len(payload) * count * 2,
		Messages:      count * 2,
	}
	p.Summary(*stats)
	return stats, nil
}
