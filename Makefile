.PHONY: all proto build clean demo benchmark dashboard \
	run-l3 run-l4-tcp run-l4-udp run-l7-http1 run-l7-http2 run-l7-grpc run-l7-grpcweb

all: proto build

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		l7/grpc/proto/echo.proto
	mv l7/grpc/proto/*.pb.go l7/grpc/pb/

build:
	mkdir -p bin
	go build -o bin/l3-icmp     ./cmd/l3-icmp
	go build -o bin/l4-tcp      ./cmd/l4-tcp
	go build -o bin/l4-udp      ./cmd/l4-udp
	go build -o bin/l7-http1    ./cmd/l7-http1
	go build -o bin/l7-http2    ./cmd/l7-http2
	go build -o bin/l7-grpc     ./cmd/l7-grpc
	go build -o bin/benchmark   ./cmd/benchmark
	go build -o bin/l7-grpcweb  ./cmd/l7-grpcweb
	go build -o bin/dashboard   ./cmd/dashboard

# Individual protocol demos
run-l3:
	go run ./cmd/l3-icmp -target=8.8.8.8 -count=5

run-l4-tcp:
	go run ./cmd/l4-tcp -mode=both

run-l4-udp:
	go run ./cmd/l4-udp -mode=both

run-l7-http1:
	go run ./cmd/l7-http1 -mode=both

run-l7-http2:
	go run ./cmd/l7-http2 -mode=both

run-l7-grpc:
	go run ./cmd/l7-grpc -mode=both

run-l7-grpcweb:
	go run ./cmd/l7-grpcweb

# Run all demos sequentially
demo: run-l4-tcp run-l4-udp run-l7-http1 run-l7-http2 run-l7-grpc

# Benchmark
benchmark:
	go run ./cmd/benchmark -iterations=100 -payload=1024 -output=results.json

# Dashboard
dashboard:
	go run ./cmd/dashboard -addr=:8080 -results=results.json

clean:
	rm -rf bin/ results.json
