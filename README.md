# 315-protocol-deep-dive

네트워크 프로토콜 L3/L4/L7 계층별 차이를 눈으로 직접 확인할 수 있는 Go 데��� 프로젝트.

각 프로토콜의 서버+클라이언트를 구현하고, 터미널 출력으��� 핸드셰이크/헤더/패킷 흐름 차이를 시각화��며, 벤치마크 + 웹 대시보드로 성능을 비교한다.

## 비�� 대���

| 계층 | 프로토콜 | 핵심 특징 |
|------|----------|-----------|
| L3 | ICMP | 핸드셰이크 없음, raw ICMP ���더, TTL |
| L4 | TCP | 3-way handshake, 순서 보장, 흐름 제어, 4-way close |
| L4 | UDP | 커넥션리스, 순서 비보장, 패킷 유실 가능, 빠른 전송 |
| L7 | HTTP/1.1 | 텍스트 헤더, 커넥션당 1 요청 vs keep-alive |
| L7 | HTTP/2 | TLS+ALPN, 바이너리 프레이밍, 멀티플렉싱, HPACK 헤더 압축 |
| L7 | gRPC | HTTP/2 위 Protobuf, Unary/ServerStream/Bidi 스트리밍 |

## 프로젝트 구조

```
315-protocol-deep-dive/
├── l3/icmp/              ICMP ping
├── l4/tcp/               TCP echo 서버/클라이언트
├── l4/udp/               UDP echo 서버/클라이언트
├── l7/http1/             HTTP/1.1 서버/클라이언트
├── l7/http2/             HTTP/2+TLS 서버/클라이언트
├── l7/grpc/              gRPC 서버/클라이언트 + proto 정의
├── benchmark/            전 프로토콜 벤치마크 (latency, throughput, conn setup)
├── dashboard/            Chart.js 웹 대시보드 + SSE 실시간 진행
├── cmd/                  각 프로토콜별 CLI 진입점
├── pkg/output/           공통 컬러 터미널 출력 포맷터
└── pkg/payload/          공통 테스트 페이로드 생성
```

## 요구사항

- Go 1.21+
- protoc + protoc-gen-go + protoc-gen-go-grpc (gRPC proto 재생성 시에만 필요, pb 파일은 커밋됨)

```bash
# macOS
brew install protobuf protoc-gen-go protoc-gen-go-grpc
```

## 빌드

```bash
# 전체 빌드
make build

# 의존성 설치
go mod download
```

## 실행

### 개별 프로토콜 데모

각 데모는 `-mode=both`(기본���)로 ���버+클라이언트를 동시에 실행하고, 터미널에 프로토콜 동작 과정을 시각화한다.

```bash
make run-l3           # ICMP ping (macOS에서는 sudo 없이 동작)
make run-l4-tcp       # TCP — 3-way handshake, 순서 보장, FIN close
make run-l4-udp       # UDP — 핸드셰이크 없음, 순서 비보장
make run-l7-http1     # HTTP/1.1 — 텍스트 헤더, keep-alive 비교
make run-l7-http2     # HTTP/2 — TLS+ALPN, 멀티플렉싱
make run-l7-grpc      # gRPC — Unary, Server Streaming, Bidi

# 전체 데모 순차 실행
make demo
```

서버/클라이언트를 별도 터미널에서 실행할 수도 있다:

```bash
# 터미널 1
go run ./cmd/l4-tcp -mode=server -addr=127.0.0.1:9001

# 터미널 2
go run ./cmd/l4-tcp -mode=client -addr=127.0.0.1:9001
```

### 터미널 출력 예시

모든 프로토콜이 동일한 출력 포맷을 사용한다:

```
══════════════════════════════════════════════════════
  L4 / TCP — 3-way Handshake, Ordered Delivery, Flow Control
══════════════════════════════════════════════════════

[  0.000ms] L4/TCP    HANDSHAKE  → SYN sent to 127.0.0.1:9001
[  0.312ms] L4/TCP    HANDSHAKE  ← SYN-ACK received
[  0.315ms] L4/TCP    HANDSHAKE  → ACK sent (connection established in 0.312ms)
[  0.320ms] L4/TCP    SEND       → Chunk #1: 256 bytes (seq offset 0)
[  0.850ms] L4/TCP    RECV       ← Echo #1: 256 bytes (ordered)
[  0.900ms] L4/TCP    CLOSE      → FIN sent (initiating graceful close)
```

```
══════════════════════════════════════════════════════
  L4 / UDP — Connectionless, Unordered, Fast
══════════════════════════════════════════════════════

[  0.000ms] L4/UDP    INFO       No handshake needed — sending immediately!
[  0.001ms] L4/UDP    SEND       → Datagram #1: 1024 bytes (fire-and-forget)
[  0.002ms] L4/UDP    SEND       → Datagram #2: 1024 bytes (fire-and-forget)
[  3.100ms] L4/UDP    RECV       ← Reply #1: 1024 bytes (arrival order may differ)
```

### 벤치마크

동일한 페이로드로 전 프로토콜의 latency, throughput, connection setup time을 비교한다.

```bash
make benchmark

# 또는 옵션 지정
go run ./cmd/benchmark -iterations=100 -payload=1024 -output=results.json
```

출력 예시:

```
┌──────────��─┬───────┬──────���───┬──────────┬──────────┬────────────┬──────────────┐
│ Protocol   │ Layer │ Avg (ms) │ P50 (ms) │ P99 (ms) │ Throughput │ Conn Setup   │
├────────────┼───────┼──────────┼──────────┼──────────┼────────────┼──────────────┤
│ TCP        │ L4    │    0.059 │    0.057 │    0.081 │    33 MB/s │       1.55ms │
│ UDP        │ L4    │    0.042 │    0.041 │    0.051 │    46 MB/s │          N/A │
│ HTTP/1.1   │ L7    │    0.110 │    0.105 │    0.174 │    18 MB/s │       0.34ms │
│ HTTP/2     │ L7    │    0.127 │    0.124 │    0.146 │    15 MB/s │       1.20ms │
│ gRPC       │ L7    │    0.095 │    0.090 │    0.124 │    21 MB/s │          N/A │
└────────────┴───────┴──────────┴──────────┴──────────┴────────────┴──────────────┘
```

### 웹 대시보드

벤치마크 결과를 Chart.js 차트로 시각화한다. 브라우저에서 직접 벤치마크를 실행할 수도 있다.

```bash
make dashboard
# http://localhost:8080
```

- Latency 비교 차트
- P50/P99 분포 차트
- Throughput 비교 차트
- Connection Setup 비교 차트
- "Run Benchmark" 버튼으로 SSE 실시간 진행 확인

### 브라우저 DevTools로 프로토콜 확인

L7 서버를 `server` 모드로 띄우고 브라우저 DevTools Network 탭에서 직접 확인할 수 있다:

```bash
# 터미��에서 서버 ���행
go run ./cmd/l7-http1 -mode=server    # http://127.0.0.1:9011
go run ./cmd/l7-http2 -mode=server    # https://127.0.0.1:9012 (self-signed cert)
```

| 확��� 포인트 | HTTP/1.1 (:9011) | HTTP/2 (:9012) |
|-------------|-------------------|----------------|
| Protocol 컬럼 | http/1.1 | h2 |
| Connection | 요청마다 ��� 커넥션 또는 keep-alive | 단일 커넥션 |
| Headers | 텍스트 그대로 | HPACK 압축 |

## 포트 배정

| 프로토콜 | 포트 |
|----------|------|
| TCP echo | 9001 |
| UDP echo | 9002 |
| HTTP/1.1 | 9011 |
| HTTP/2   | 9012 |
| gRPC     | 9013 |
| Dashboard | 8080 |

## 외부 의존성

| 패키지 | 용도 |
|--------|------|
| `golang.org/x/net/icmp` | ICMP raw socket |
| `golang.org/x/net/ipv4` | IPv4 control messages |
| `google.golang.org/grpc` | gRPC ���버/클라이언트 |
| `google.golang.org/protobuf` | Protobuf ���타임 |
| `github.com/fatih/color` | 터미널 컬러 출력 |

나머지는 전부 Go 표준 라이브러리 (`net`, `net/http`, `crypto/tls`, `encoding/json` ��).
