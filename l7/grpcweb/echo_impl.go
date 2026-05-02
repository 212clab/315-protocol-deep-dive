package grpcweb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/212clab/315-protocol-deep-dive/l7/grpc/pb"
	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

type echoServer struct {
	pb.UnimplementedEchoServiceServer
	p *output.Printer
}

func (s *echoServer) Echo(_ context.Context, req *pb.EchoRequest) (*pb.EchoResponse, error) {
	start := time.Now()

	protoSize := len(req.Payload) + 8
	jsonEquiv := estimateJSONSize(req)

	s.p.Log(output.PhaseReceive, "L7", "gRPC-W",
		fmt.Sprintf("Unary Echo seq=%d: %d bytes", req.Sequence, len(req.Payload)))
	s.p.Log(output.PhaseInfo, "L7", "gRPC-W",
		fmt.Sprintf("  Protobuf: ~%d bytes vs JSON: ~%d bytes (%.0f%% smaller)",
			protoSize, jsonEquiv, (1-float64(protoSize)/float64(jsonEquiv))*100))

	return &pb.EchoResponse{
		Sequence:          req.Sequence,
		Payload:           req.Payload,
		ServerTimestampNs: time.Now().UnixNano(),
		ProcessingNs:      time.Since(start).Nanoseconds(),
	}, nil
}

func (s *echoServer) EchoServerStream(req *pb.EchoRequest, stream pb.EchoService_EchoServerStreamServer) error {
	s.p.Log(output.PhaseReceive, "L7", "gRPC-W",
		fmt.Sprintf("ServerStream open: seq=%d, sending 5 responses", req.Sequence))

	for i := 1; i <= 5; i++ {
		if err := stream.Send(&pb.EchoResponse{
			Sequence:          int32(i),
			Payload:           req.Payload,
			ServerTimestampNs: time.Now().UnixNano(),
		}); err != nil {
			return err
		}
		s.p.Log(output.PhaseSend, "L7", "gRPC-W",
			fmt.Sprintf("ServerStream msg %d/5", i))
		time.Sleep(10 * time.Millisecond)
	}
	return nil
}

func (s *echoServer) EchoBidi(stream pb.EchoService_EchoBidiServer) error {
	s.p.Log(output.PhaseInfo, "L7", "gRPC-W", "BidiStream opened")
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		s.p.Log(output.PhaseReceive, "L7", "gRPC-W",
			fmt.Sprintf("BidiStream recv seq=%d", req.Sequence))

		if err := stream.Send(&pb.EchoResponse{
			Sequence:          req.Sequence,
			Payload:           req.Payload,
			ServerTimestampNs: time.Now().UnixNano(),
		}); err != nil {
			return err
		}
		s.p.Log(output.PhaseSend, "L7", "gRPC-W",
			fmt.Sprintf("BidiStream send seq=%d", req.Sequence))
	}
}

func estimateJSONSize(req *pb.EchoRequest) int {
	j, _ := json.Marshal(map[string]interface{}{
		"sequence":     req.Sequence,
		"payload":      req.Payload,
		"timestamp_ns": req.TimestampNs,
	})
	return len(j)
}
