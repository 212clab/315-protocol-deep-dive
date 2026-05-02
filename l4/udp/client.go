package udp

import (
	"fmt"
	"net"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// RunClient sends datagrams to the server and collects replies.
// Demonstrates: no handshake, no ordering guarantee, potential loss.
func RunClient(p *output.Printer, serverAddr string, payload []byte, count int) (*output.Stats, error) {
	totalStart := time.Now()

	p.Log(output.PhaseInfo, "L4", "UDP", "No handshake needed — sending immediately!")

	udpAddr, err := net.ResolveUDPAddr("udp", serverAddr)
	if err != nil {
		return nil, fmt.Errorf("udp resolve: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, fmt.Errorf("udp dial: %w", err)
	}
	defer conn.Close()

	connSetup := time.Since(totalStart) // virtually zero — no handshake
	p.Log(output.PhaseInfo, "L4", "UDP", fmt.Sprintf("Socket ready in %s (no 3-way handshake!)", connSetup))

	// --- Send all datagrams rapidly ---
	dataStart := time.Now()
	totalSent := 0

	for i := 1; i <= count; i++ {
		n, err := conn.Write(payload)
		if err != nil {
			p.Log(output.PhaseInfo, "L4", "UDP", fmt.Sprintf("Write error on datagram #%d: %v", i, err))
			continue
		}
		totalSent += n
		p.Log(output.PhaseSend, "L4", "UDP", fmt.Sprintf("Datagram #%d: %d bytes (fire-and-forget)", i, n))
	}

	// --- Collect replies with timeout ---
	totalRecv := 0
	received := 0
	recvOrder := []int{}
	buf := make([]byte, 65536)

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	for i := 0; i < count; i++ {
		n, err := conn.Read(buf)
		if err != nil {
			break // timeout or error — some datagrams may be lost
		}
		received++
		totalRecv += n

		// The first byte pattern can indicate which datagram this is
		recvOrder = append(recvOrder, received)
		p.Log(output.PhaseReceive, "L4", "UDP", fmt.Sprintf("Reply #%d: %d bytes (arrival order may differ from send order)", received, n))
	}
	dataTransfer := time.Since(dataStart)

	// --- Report loss ---
	lost := count - received
	if lost > 0 {
		p.Log(output.PhaseInfo, "L4", "UDP", fmt.Sprintf("⚠ %d/%d datagrams lost (no retransmission in UDP!)", lost, count))
	} else {
		p.Log(output.PhaseInfo, "L4", "UDP", fmt.Sprintf("All %d datagrams received (no loss this time)", count))
	}

	p.Log(output.PhaseInfo, "L4", "UDP", "No close handshake — just stop sending")

	totalTime := time.Since(totalStart)

	stats := &output.Stats{
		Protocol:      "UDP",
		Layer:         "L4",
		TotalTime:     totalTime,
		ConnSetup:     connSetup,
		DataTransfer:  dataTransfer,
		BytesSent:     totalSent,
		BytesReceived: totalRecv,
		Messages:      received,
	}

	p.Summary(*stats)
	return stats, nil
}
