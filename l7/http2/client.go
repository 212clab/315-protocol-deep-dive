package http2

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// RunClient makes concurrent HTTP/2 requests over a single TLS connection.
// Demonstrates: TLS handshake, ALPN, multiplexing, header compression.
func RunClient(p *output.Printer, baseURL string, payload []byte, concurrency int) (*output.Stats, error) {
	totalStart := time.Now()

	_, certPool, err := GenerateSelfSignedCert()
	if err != nil {
		return nil, fmt.Errorf("generate cert: %w", err)
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // self-signed cert
			NextProtos:         []string{"h2"},
		},
		ForceAttemptHTTP2: true,
	}
	_ = certPool // we use InsecureSkipVerify for simplicity
	client := &http.Client{Transport: transport}

	// --- TLS + ALPN Handshake ---
	p.Log(output.PhaseHandshake, "L7", "HTTP2", "Initiating TLS handshake with ALPN (offering: h2)")

	connStart := time.Now()
	// First request establishes the connection
	resp, err := client.Post(baseURL+"/echo", "application/octet-stream", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("http2 initial request: %w", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	connSetup := time.Since(connStart)

	p.Log(output.PhaseHandshake, "L7", "HTTP2", fmt.Sprintf("TLS handshake complete, negotiated: %s", resp.Proto))
	p.Log(output.PhaseHandshake, "L7", "HTTP2", fmt.Sprintf("Connection setup: %s (includes TLS + ALPN)", connSetup))

	// Log first response headers
	p.Log(output.PhaseInfo, "L7", "HTTP2", "── First Response Headers ──")
	keys := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range resp.Header[k] {
			p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("  %s: %s", k, v))
		}
	}
	p.Log(output.PhaseReceive, "L7", "HTTP2", fmt.Sprintf("Response #1: %s, %d bytes, RTT=%s", resp.Proto, len(body), connSetup))

	// --- Multiplexing: concurrent requests on same connection ---
	if concurrency > 1 {
		p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("── Multiplexing: %d concurrent requests on 1 connection ──", concurrency))

		var wg sync.WaitGroup
		var totalRecv atomic.Int64

		muxStart := time.Now()
		for i := 2; i <= concurrency; i++ {
			wg.Add(1)
			go func(reqNum int) {
				defer wg.Done()
				reqStart := time.Now()

				resp, err := client.Post(baseURL+"/echo", "application/octet-stream", bytes.NewReader(payload))
				if err != nil {
					p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("Request #%d error: %v", reqNum, err))
					return
				}
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				rtt := time.Since(reqStart)
				totalRecv.Add(int64(len(body)))

				p.Log(output.PhaseSend, "L7", "HTTP2", fmt.Sprintf("Request #%d: POST /echo (%d bytes) [multiplexed stream]", reqNum, len(payload)))
				p.Log(output.PhaseReceive, "L7", "HTTP2", fmt.Sprintf("Response #%d: %s, %d bytes, RTT=%s [same connection]", reqNum, resp.Proto, len(body), rtt))
			}(i)
		}
		wg.Wait()
		muxTime := time.Since(muxStart)

		p.Log(output.PhaseInfo, "L7", "HTTP2", fmt.Sprintf("All %d requests completed in %s (multiplexed on single conn)", concurrency-1, muxTime))
		p.Log(output.PhaseInfo, "L7", "HTTP2", "Compare: HTTP/1.1 would need separate connections or sequential requests")
	}

	totalTime := time.Since(totalStart)

	stats := &output.Stats{
		Protocol:      "HTTP/2",
		Layer:         "L7",
		TotalTime:     totalTime,
		ConnSetup:     connSetup,
		DataTransfer:  totalTime - connSetup,
		BytesSent:     len(payload) * concurrency,
		BytesReceived: len(payload) * concurrency,
		Messages:      concurrency,
	}
	p.Summary(*stats)
	return stats, nil
}
