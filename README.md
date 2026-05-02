# 315-protocol-deep-dive

네트워크 프로토콜 L3/L4/L7 계층별 차이를 터미널 + 웹 대시보드로 직접 확인하는 Go 프로젝트.

## 비교 대상

| 계층 | 프로토콜 | 핵심 특징 |
|------|----------|-----------|
| L3 | ICMP | 핸드셰이크 없음, raw ICMP 헤더, TTL |
| L4 | TCP | 3-way handshake, 순서 보장, 흐름 제어 |
| L4 | UDP | 커넥션리스, 순서 비보장, 패킷 유실 가능 |
| L7 | HTTP/1.1 | 텍스트 헤더, 커넥션당 1 요청 vs keep-alive |
| L7 | HTTP/2 | TLS+ALPN, 멀티플렉싱, HPACK 헤더 압축 |
| L7 | gRPC | HTTP/2 위 Protobuf, Unary/ServerStream/Bidi |
| L7 | gRPC-Web | 브라우저에서 gRPC 호출, HTTP/1.1 프록시 경유, DevTools 확인 가능 |

## 구조

```
├── l3/icmp/           ICMP ping
├── l4/tcp/            TCP echo 서버/클라이언트
├── l4/udp/            UDP echo 서버/클라이언트
├── l7/http1/          HTTP/1.1 서버/클라이언트
├── l7/http2/          HTTP/2+TLS 서버/클라이언트
├── l7/grpc/           gRPC 서버/클라이언트 + proto
├── l7/grpcweb/        gRPC-Web 프록시 + 브라우저 데모
├── benchmark/         전 프로토콜 벤치마크
├── dashboard/         Chart.js 웹 대시보드
├── cmd/               CLI 진입점
└── pkg/               공통 유틸 (터미널 출력, 페이로드)
```

## 실행

```bash
go mod download

# 개별 데모
make run-l3           # ICMP ping
make run-l4-tcp       # TCP
make run-l4-udp       # UDP
make run-l7-http1     # HTTP/1.1
make run-l7-http2     # HTTP/2
make run-l7-grpc      # gRPC
make run-l7-grpcweb   # gRPC-Web (브라우저에서 http://127.0.0.1:9014)

# 벤치마크
make benchmark        # results.json 생성

# 웹 대시보드
make dashboard        # http://localhost:8080
```

## gRPC vs gRPC-Web

```
gRPC (native)                    gRPC-Web
  Client (Go/Java/Python)          Browser (JavaScript)
       │                                │
       │ HTTP/2 직접                     │ HTTP/1.1
       │ binary protobuf               │ grpc-web+proto
       ▼                                ▼
  gRPC Server (:9013)             grpc-web Wrapper (:9014)
                                        │
                                        │ native gRPC
                                        ▼
                                  gRPC Server (:9013)
```

gRPC-Web 서버를 띄우고 `http://127.0.0.1:9014` 를 브라우저에서 열면, DevTools Network 탭에서 grpc-web 요청/응답을 직접 확인할 수 있다.

## 포트

| TCP: 9001 | UDP: 9002 | HTTP/1.1: 9011 | HTTP/2: 9012 | gRPC: 9013 | gRPC-Web: 9014 | Dashboard: 8080 |
|-----------|-----------|----------------|--------------|------------|----------------|-----------------|
