package tcp

import (
	"fmt"
	"io"
	"net"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// RunClient dials the server and sends payload, then reads the echo.
// It logs the 3-way handshake timing, ordered data transfer, and close.
func RunClient(p *output.Printer, serverAddr string, payload []byte) (*output.Stats, error) {
	totalStart := time.Now()

	// --- 3-way handshake ---
	p.Log(output.PhaseHandshake, "L4", "TCP", fmt.Sprintf("→ SYN sent to %s", serverAddr))

	connStart := time.Now()
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		return nil, fmt.Errorf("tcp dial: %w", err)
	}
	defer conn.Close()
	connSetup := time.Since(connStart)

	p.Log(output.PhaseHandshake, "L4", "TCP", fmt.Sprintf("← SYN-ACK received from %s", serverAddr))
	p.Log(output.PhaseHandshake, "L4", "TCP", fmt.Sprintf("→ ACK sent (connection established in %s)", connSetup))

	// --- Send payload in chunks to show ordering ---
	chunkSize := len(payload) / 4
	if chunkSize == 0 {
		chunkSize = len(payload)
	}

	dataStart := time.Now()
	totalSent := 0
	totalRecv := 0
	chunks := 0

	for offset := 0; offset < len(payload); offset += chunkSize {
		end := offset + chunkSize
		if end > len(payload) {
			end = len(payload)
		}
		chunk := payload[offset:end]
		chunks++

		n, err := conn.Write(chunk)
		if err != nil {
			return nil, fmt.Errorf("tcp write: %w", err)
		}
		totalSent += n
		p.Log(output.PhaseSend, "L4", "TCP", fmt.Sprintf("Chunk #%d: %d bytes (seq offset %d, total sent: %d B)", chunks, n, offset, totalSent))

		// Read echo back
		echoBuf := make([]byte, n)
		nRead, err := io.ReadFull(conn, echoBuf)
		if err != nil {
			return nil, fmt.Errorf("tcp read: %w", err)
		}
		totalRecv += nRead
		p.Log(output.PhaseReceive, "L4", "TCP", fmt.Sprintf("Echo #%d: %d bytes (ordered, total recv: %d B)", chunks, nRead, totalRecv))
	}
	dataTransfer := time.Since(dataStart)

	// --- Graceful close (FIN) ---
	p.Log(output.PhaseClose, "L4", "TCP", "→ FIN sent (initiating graceful close)")
	conn.Close()
	p.Log(output.PhaseClose, "L4", "TCP", "← FIN-ACK received (connection terminated)")

	totalTime := time.Since(totalStart)

	stats := &output.Stats{
		Protocol:      "TCP",
		Layer:         "L4",
		TotalTime:     totalTime,
		ConnSetup:     connSetup,
		DataTransfer:  dataTransfer,
		BytesSent:     totalSent,
		BytesReceived: totalRecv,
		Messages:      chunks,
	}

	p.Summary(*stats)
	return stats, nil
}
