package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l7/grpc/pb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

// RunClient exercises all RPC patterns: unary, server streaming, bidirectional.
func RunClient(p *output.Printer, serverAddr string, payload []byte) (*output.Stats, error) {
	totalStart := time.Now()

	// --- Connection setup ---
	p.Log(output.PhaseHandshake, "L7", "gRPC", fmt.Sprintf("Dialing %s (HTTP/2 transport)", serverAddr))

	connStart := time.Now()
	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}
	defer conn.Close()
	connSetup := time.Since(connStart)

	client := pb.NewEchoServiceClient(conn)
	p.Log(output.PhaseHandshake, "L7", "gRPC", fmt.Sprintf("Connected in %s (HTTP/2, no TLS for demo)", connSetup))

	// Show protobuf vs JSON size comparison
	req := &pb.EchoRequest{
		Sequence:    1,
		Payload:     payload,
		TimestampNs: time.Now().UnixNano(),
	}
	protoBytes, _ := proto.Marshal(req)
	jsonBytes, _ := json.Marshal(map[string]interface{}{
		"sequence":     req.Sequence,
		"payload":      req.Payload,
		"timestamp_ns": req.TimestampNs,
	})
	p.Log(output.PhaseInfo, "L7", "gRPC",
		fmt.Sprintf("Payload encoding: Protobuf=%d bytes vs JSON=%d bytes (%.0f%% smaller)",
			len(protoBytes), len(jsonBytes), (1-float64(len(protoBytes))/float64(len(jsonBytes)))*100))

	// --- 1. Unary RPC ---
	p.Log(output.PhaseInfo, "L7", "gRPC", "── Unary RPC: single request → single response ──")

	ctx := context.Background()
	totalSent := 0
	totalRecv := 0

	for i := 1; i <= 3; i++ {
		reqStart := time.Now()
		resp, err := client.Echo(ctx, &pb.EchoRequest{
			Sequence:    int32(i),
			Payload:     payload,
			TimestampNs: time.Now().UnixNano(),
		})
		if err != nil {
			return nil, fmt.Errorf("unary echo: %w", err)
		}
		rtt := time.Since(reqStart)
		totalSent += len(payload)
		totalRecv += len(resp.Payload)

		p.Log(output.PhaseSend, "L7", "gRPC",
			fmt.Sprintf("Unary #%d: POST /echo.EchoService/Echo (%d bytes)", i, len(payload)))
		p.Log(output.PhaseReceive, "L7", "gRPC",
			fmt.Sprintf("Unary #%d response: %d bytes, server_processing=%dns, RTT=%s",
				i, len(resp.Payload), resp.ProcessingNs, rtt))
	}

	// --- 2. Server Streaming RPC ---
	p.Log(output.PhaseInfo, "L7", "gRPC", "── Server Streaming: one request → stream of responses ──")

	streamStart := time.Now()
	stream, err := client.EchoServerStream(ctx, &pb.EchoRequest{
		Sequence:    1,
		Payload:     payload,
		TimestampNs: time.Now().UnixNano(),
	})
	if err != nil {
		return nil, fmt.Errorf("server stream: %w", err)
	}
	totalSent += len(payload)

	p.Log(output.PhaseSend, "L7", "gRPC", "Stream opened: EchoServerStream")

	streamMsgs := 0
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("stream recv: %w", err)
		}
		streamMsgs++
		totalRecv += len(resp.Payload)
		p.Log(output.PhaseReceive, "L7", "gRPC",
			fmt.Sprintf("Stream msg %d: seq=%d, %d bytes", streamMsgs, resp.Sequence, len(resp.Payload)))
	}
	streamTime := time.Since(streamStart)
	p.Log(output.PhaseClose, "L7", "gRPC",
		fmt.Sprintf("Stream closed (%d messages in %s)", streamMsgs, streamTime))

	// --- 3. Bidirectional Streaming ---
	p.Log(output.PhaseInfo, "L7", "gRPC", "── Bidirectional Streaming: stream ↔ stream ──")

	bidi, err := client.EchoBidi(ctx)
	if err != nil {
		return nil, fmt.Errorf("bidi stream: %w", err)
	}

	bidiCount := 3
	for i := 1; i <= bidiCount; i++ {
		if err := bidi.Send(&pb.EchoRequest{
			Sequence:    int32(i),
			Payload:     payload,
			TimestampNs: time.Now().UnixNano(),
		}); err != nil {
			return nil, fmt.Errorf("bidi send: %w", err)
		}
		totalSent += len(payload)
		p.Log(output.PhaseSend, "L7", "gRPC", fmt.Sprintf("Bidi send seq=%d: %d bytes", i, len(payload)))

		resp, err := bidi.Recv()
		if err != nil {
			return nil, fmt.Errorf("bidi recv: %w", err)
		}
		totalRecv += len(resp.Payload)
		p.Log(output.PhaseReceive, "L7", "gRPC", fmt.Sprintf("Bidi recv seq=%d: %d bytes", resp.Sequence, len(resp.Payload)))
	}
	bidi.CloseSend()
	p.Log(output.PhaseClose, "L7", "gRPC", "Bidi stream closed")

	totalTime := time.Since(totalStart)

	stats := &output.Stats{
		Protocol:      "gRPC",
		Layer:         "L7",
		TotalTime:     totalTime,
		ConnSetup:     connSetup,
		DataTransfer:  totalTime - connSetup,
		BytesSent:     totalSent,
		BytesReceived: totalRecv,
		Messages:      3 + streamMsgs + bidiCount*2,
	}
	p.Summary(*stats)
	return stats, nil
}
