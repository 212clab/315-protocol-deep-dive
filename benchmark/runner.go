package benchmark

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	grpcDemo "github.com/212clab/315-protocol-deep-dive/l7/grpc"
	"github.com/212clab/315-protocol-deep-dive/l7/grpc/pb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"github.com/212clab/315-protocol-deep-dive/pkg/payload"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"context"

	http2pkg "github.com/212clab/315-protocol-deep-dive/l7/http2"
)

// Config controls a benchmark run
type Config struct {
	Iterations  int
	PayloadSize int
	Warmup      int
}

// ProgressFunc is called with progress updates
type ProgressFunc func(protocol string, current, total int)

// Run executes the full benchmark suite
func Run(cfg Config, onProgress ProgressFunc) (*BenchmarkReport, error) {
	if cfg.Warmup == 0 {
		cfg.Warmup = 5
	}

	data := payload.Generate(cfg.PayloadSize)
	p := output.NewSilent()
	_ = p

	report := &BenchmarkReport{
		Timestamp: time.Now(),
		System:    NewSystemInfo(),
	}

	benchmarks := []struct {
		name  string
		layer string
		fn    func() (*ProtocolResult, error)
	}{
		{"TCP", "L4", func() (*ProtocolResult, error) { return benchmarkTCP(p, data, cfg) }},
		{"UDP", "L4", func() (*ProtocolResult, error) { return benchmarkUDP(p, data, cfg) }},
		{"HTTP/1.1", "L7", func() (*ProtocolResult, error) { return benchmarkHTTP1(p, data, cfg) }},
		{"HTTP/2", "L7", func() (*ProtocolResult, error) { return benchmarkHTTP2(p, data, cfg) }},
		{"gRPC", "L7", func() (*ProtocolResult, error) { return benchmarkGRPC(p, data, cfg) }},
	}

	for i, b := range benchmarks {
		if onProgress != nil {
			onProgress(b.name, i+1, len(benchmarks))
		}

		result, err := b.fn()
		if err != nil {
			fmt.Printf("  ⚠ %s benchmark failed: %v\n", b.name, err)
			continue
		}
		report.Results = append(report.Results, *result)
	}

	return report, nil
}

func benchmarkTCP(p *output.Printer, data []byte, cfg Config) (*ProtocolResult, error) {
	// Start server
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	addr := ln.Addr().String()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 65536)
				for {
					n, err := c.Read(buf)
					if err != nil {
						return
					}
					c.Write(buf[:n])
				}
			}(conn)
		}
	}()

	// Warmup
	for i := 0; i < cfg.Warmup; i++ {
		tcpRoundTrip(addr, data)
	}

	// Benchmark
	latencies := make([]time.Duration, 0, cfg.Iterations)
	var connSetupTotal time.Duration

	for i := 0; i < cfg.Iterations; i++ {
		connStart := time.Now()
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			continue
		}
		connSetup := time.Since(connStart)
		connSetupTotal += connSetup

		start := time.Now()
		conn.Write(data)
		buf := make([]byte, len(data))
		io.ReadFull(conn, buf)
		latencies = append(latencies, time.Since(start))
		conn.Close()
	}

	return buildResult("TCP", "L4", data, cfg, latencies, connSetupTotal), nil
}

func tcpRoundTrip(addr string, data []byte) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.Write(data)
	buf := make([]byte, len(data))
	io.ReadFull(conn, buf)
}

func benchmarkUDP(_ *output.Printer, data []byte, cfg Config) (*ProtocolResult, error) {
	// Start server
	serverAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	serverConn, err := net.ListenUDP("udp", serverAddr)
	if err != nil {
		return nil, err
	}
	defer serverConn.Close()
	addr := serverConn.LocalAddr().String()

	go func() {
		buf := make([]byte, 65536)
		for {
			n, remote, err := serverConn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			serverConn.WriteToUDP(buf[:n], remote)
		}
	}()

	udpAddr, _ := net.ResolveUDPAddr("udp", addr)

	// Warmup
	for i := 0; i < cfg.Warmup; i++ {
		c, _ := net.DialUDP("udp", nil, udpAddr)
		c.Write(data)
		buf := make([]byte, len(data))
		c.SetReadDeadline(time.Now().Add(time.Second))
		c.Read(buf)
		c.Close()
	}

	// Benchmark
	latencies := make([]time.Duration, 0, cfg.Iterations)
	errors := 0

	for i := 0; i < cfg.Iterations; i++ {
		c, err := net.DialUDP("udp", nil, udpAddr)
		if err != nil {
			errors++
			continue
		}

		start := time.Now()
		c.Write(data)
		buf := make([]byte, len(data))
		c.SetReadDeadline(time.Now().Add(time.Second))
		_, err = c.Read(buf)
		if err != nil {
			errors++
			c.Close()
			continue
		}
		latencies = append(latencies, time.Since(start))
		c.Close()
	}

	result := buildResult("UDP", "L4", data, cfg, latencies, 0)
	result.Errors = errors
	return result, nil
}

func benchmarkHTTP1(_ *output.Printer, data []byte, cfg Config) (*ProtocolResult, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Write(body)
	})

	server := &http.Server{
		Handler:      mux,
		TLSNextProto: make(map[string]func(*http.Server, *tls.Conn, http.Handler)),
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	go server.Serve(ln)

	url := fmt.Sprintf("http://%s/echo", ln.Addr().String())
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 1}}

	// Warmup
	for i := 0; i < cfg.Warmup; i++ {
		resp, _ := client.Post(url, "application/octet-stream", bytes.NewReader(data))
		if resp != nil {
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	}

	// Benchmark
	latencies := make([]time.Duration, 0, cfg.Iterations)
	var connSetupTotal time.Duration

	for i := 0; i < cfg.Iterations; i++ {
		start := time.Now()
		resp, err := client.Post(url, "application/octet-stream", bytes.NewReader(data))
		if err != nil {
			continue
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
		latencies = append(latencies, time.Since(start))
	}

	// Measure conn setup separately
	noKA := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for i := 0; i < 5; i++ {
		start := time.Now()
		resp, _ := noKA.Post(url, "application/octet-stream", bytes.NewReader(data))
		if resp != nil {
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
		connSetupTotal += time.Since(start)
	}
	connSetupTotal /= 5

	return buildResult("HTTP/1.1", "L7", data, cfg, latencies, connSetupTotal), nil
}

func benchmarkHTTP2(_ *output.Printer, data []byte, cfg Config) (*ProtocolResult, error) {
	cert, _, err := http2pkg.GenerateSelfSignedCert()
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Write(body)
	})

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"h2"},
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", tlsConfig)
	if err != nil {
		return nil, err
	}
	defer ln.Close()

	server := &http.Server{Handler: mux, TLSConfig: tlsConfig}
	go server.Serve(ln)

	url := fmt.Sprintf("https://%s/echo", ln.Addr().String())
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
			ForceAttemptHTTP2:  true,
		},
	}

	// Warmup
	for i := 0; i < cfg.Warmup; i++ {
		resp, _ := client.Post(url, "application/octet-stream", bytes.NewReader(data))
		if resp != nil {
			io.ReadAll(resp.Body)
			resp.Body.Close()
		}
	}

	// Benchmark
	latencies := make([]time.Duration, 0, cfg.Iterations)

	// Measure conn setup (first request includes TLS)
	client2 := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
			ForceAttemptHTTP2:  true,
		},
	}
	connStart := time.Now()
	resp, _ := client2.Post(url, "application/octet-stream", bytes.NewReader(data))
	if resp != nil {
		io.ReadAll(resp.Body)
		resp.Body.Close()
	}
	connSetup := time.Since(connStart)

	for i := 0; i < cfg.Iterations; i++ {
		start := time.Now()
		resp, err := client.Post(url, "application/octet-stream", bytes.NewReader(data))
		if err != nil {
			continue
		}
		io.ReadAll(resp.Body)
		resp.Body.Close()
		latencies = append(latencies, time.Since(start))
	}

	return buildResult("HTTP/2", "L7", data, cfg, latencies, connSetup), nil
}

func benchmarkGRPC(_ *output.Printer, data []byte, cfg Config) (*ProtocolResult, error) {
	p := output.NewSilent()
	ln, s, err := grpcDemo.StartServer(p, "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	defer s.GracefulStop()

	addr := ln.Addr().String()
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := pb.NewEchoServiceClient(conn)
	ctx := context.Background()

	// Warmup
	for i := 0; i < cfg.Warmup; i++ {
		client.Echo(ctx, &pb.EchoRequest{Sequence: int32(i), Payload: data, TimestampNs: time.Now().UnixNano()})
	}

	// Benchmark
	latencies := make([]time.Duration, 0, cfg.Iterations)

	for i := 0; i < cfg.Iterations; i++ {
		start := time.Now()
		_, err := client.Echo(ctx, &pb.EchoRequest{
			Sequence:    int32(i),
			Payload:     data,
			TimestampNs: time.Now().UnixNano(),
		})
		if err != nil {
			continue
		}
		latencies = append(latencies, time.Since(start))
	}

	return buildResult("gRPC", "L7", data, cfg, latencies, 0), nil
}

func buildResult(protocol, layer string, data []byte, cfg Config, latencies []time.Duration, connSetup time.Duration) *ProtocolResult {
	if len(latencies) == 0 {
		return &ProtocolResult{
			Protocol:    protocol,
			Layer:       layer,
			PayloadSize: len(data),
			Iterations:  cfg.Iterations,
			Errors:      cfg.Iterations,
		}
	}

	var total time.Duration
	for _, l := range latencies {
		total += l
	}
	avg := total / time.Duration(len(latencies))

	// Throughput: bytes / time
	totalBytes := float64(len(data)*2*len(latencies)) // sent + received
	throughput := totalBytes / total.Seconds() / (1024 * 1024) // MB/s

	return &ProtocolResult{
		Protocol:     protocol,
		Layer:        layer,
		PayloadSize:  len(data),
		Iterations:   cfg.Iterations,
		TotalTimeNs:  total.Nanoseconds(),
		AvgLatencyNs: avg.Nanoseconds(),
		P50LatencyNs: ComputePercentile(latencies, 50).Nanoseconds(),
		P99LatencyNs: ComputePercentile(latencies, 99).Nanoseconds(),
		ThroughputMB: throughput,
		ConnSetupNs:  connSetup.Nanoseconds(),
		Errors:       cfg.Iterations - len(latencies),
	}
}
