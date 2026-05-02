package udp

import (
	"fmt"
	"math/rand"
	"net"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// StartServer listens for UDP datagrams and echoes them back.
// No connection state — each datagram is independent.
// Intentionally introduces random delay to demonstrate reordering.
func StartServer(p *output.Printer, addr string) (*net.UDPConn, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("udp resolve: %w", err)
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return nil, fmt.Errorf("udp listen: %w", err)
	}

	p.Log(output.PhaseInfo, "L4", "UDP", fmt.Sprintf("Server listening on %s (connectionless)", addr))

	go func() {
		buf := make([]byte, 65536)
		seq := 0
		for {
			n, remoteAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				return // conn closed
			}
			seq++
			data := make([]byte, n)
			copy(data, buf[:n])
			localSeq := seq

			p.Log(output.PhaseReceive, "L4", "UDP", fmt.Sprintf("Server recv datagram #%d: %d bytes from %s", localSeq, n, remoteAddr))

			// Random delay to simulate network reordering
			go func() {
				delay := time.Duration(rand.Intn(5)) * time.Millisecond
				if delay > 0 {
					time.Sleep(delay)
				}
				conn.WriteToUDP(data, remoteAddr)
				p.Log(output.PhaseSend, "L4", "UDP", fmt.Sprintf("Server echo datagram #%d: %d bytes (delay: %s)", localSeq, len(data), delay))
			}()
		}
	}()

	return conn, nil
}
