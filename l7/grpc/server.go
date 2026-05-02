package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l7/grpc/pb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"google.golang.org/grpc"
)

type echoServer struct {
	pb.UnimplementedEchoServiceServer
	p *output.Printer
}

// StartServer runs a gRPC server on addr.
// Implements unary, server streaming, and bidirectional streaming.
func StartServer(p *output.Printer, addr string) (net.Listener, *grpc.Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("grpc listen: %w", err)
	}

	s := grpc.NewServer()
	pb.RegisterEchoServiceServer(s, &echoServer{p: p})

	p.Log(output.PhaseInfo, "L7", "gRPC", fmt.Sprintf("Server listening on %s (gRPC over HTTP/2)", addr))

	go s.Serve(ln)

	return ln, s, nil
}

// Echo implements unary RPC
func (s *echoServer) Echo(_ context.Context, req *pb.EchoRequest) (*pb.EchoResponse, error) {
	start := time.Now()

	protoSize := len(req.Payload) + 8 // approximate protobuf wire size
	jsonEquiv := estimateJSONSize(req)

	s.p.Log(output.PhaseReceive, "L7", "gRPC",
		fmt.Sprintf("Unary Echo seq=%d: %d bytes payload", req.Sequence, len(req.Payload)))
	s.p.Log(output.PhaseInfo, "L7", "gRPC",
		fmt.Sprintf("  Protobuf wire: ~%d bytes vs JSON equiv: ~%d bytes (%.0f%% smaller)",
			protoSize, jsonEquiv, (1-float64(protoSize)/float64(jsonEquiv))*100))

	resp := &pb.EchoResponse{
		Sequence:          req.Sequence,
		Payload:           req.Payload,
		ServerTimestampNs: time.Now().UnixNano(),
		ProcessingNs:      time.Since(start).Nanoseconds(),
	}

	s.p.Log(output.PhaseSend, "L7", "gRPC",
		fmt.Sprintf("Unary response seq=%d, processing=%s", req.Sequence, time.Since(start)))

	return resp, nil
}

// EchoServerStream implements server-side streaming
func (s *echoServer) EchoServerStream(req *pb.EchoRequest, stream pb.EchoService_EchoServerStreamServer) error {
	s.p.Log(output.PhaseReceive, "L7", "gRPC",
		fmt.Sprintf("ServerStream open: seq=%d, will send 5 responses", req.Sequence))

	for i := 1; i <= 5; i++ {
		resp := &pb.EchoResponse{
			Sequence:          int32(i),
			Payload:           req.Payload,
			ServerTimestampNs: time.Now().UnixNano(),
		}
		if err := stream.Send(resp); err != nil {
			return err
		}
		s.p.Log(output.PhaseSend, "L7", "gRPC",
			fmt.Sprintf("ServerStream msg %d/5: %d bytes", i, len(req.Payload)))
		time.Sleep(10 * time.Millisecond) // simulate processing
	}

	s.p.Log(output.PhaseClose, "L7", "gRPC", "ServerStream closed")
	return nil
}

// EchoBidi implements bidirectional streaming
func (s *echoServer) EchoBidi(stream pb.EchoService_EchoBidiServer) error {
	s.p.Log(output.PhaseInfo, "L7", "gRPC", "BidiStream opened")

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			s.p.Log(output.PhaseClose, "L7", "gRPC", "BidiStream: client closed send")
			return nil
		}
		if err != nil {
			return err
		}

		s.p.Log(output.PhaseReceive, "L7", "gRPC",
			fmt.Sprintf("BidiStream recv seq=%d: %d bytes", req.Sequence, len(req.Payload)))

		resp := &pb.EchoResponse{
			Sequence:          req.Sequence,
			Payload:           req.Payload,
			ServerTimestampNs: time.Now().UnixNano(),
		}
		if err := stream.Send(resp); err != nil {
			return err
		}
		s.p.Log(output.PhaseSend, "L7", "gRPC",
			fmt.Sprintf("BidiStream send seq=%d: %d bytes", req.Sequence, len(req.Payload)))
	}
}

func estimateJSONSize(req *pb.EchoRequest) int {
	j, _ := json.Marshal(map[string]interface{}{
		"sequence":     req.Sequence,
		"payload":      req.Payload, // base64 encoded in JSON
		"timestamp_ns": req.TimestampNs,
	})
	return len(j)
}
