package tcp

import (
	"fmt"
	"io"
	"net"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
)

// StartServer listens on addr and echoes back any received data.
// It logs the connection accept, each read/write, and graceful close.
// Returns the listener so the caller can close it.
func StartServer(p *output.Printer, addr string) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("tcp listen: %w", err)
	}

	p.Log(output.PhaseInfo, "L4", "TCP", fmt.Sprintf("Server listening on %s", addr))

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return // listener closed
			}
			go handleConn(p, conn)
		}
	}()

	return ln, nil
}

func handleConn(p *output.Printer, conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	p.Log(output.PhaseHandshake, "L4", "TCP", fmt.Sprintf("Connection accepted from %s (3-way handshake completed by kernel)", remote))

	buf := make([]byte, 65536)
	seq := 0
	totalBytes := 0

	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				p.Log(output.PhaseInfo, "L4", "TCP", fmt.Sprintf("Read error: %v", err))
			}
			break
		}
		seq++
		totalBytes += n
		p.Log(output.PhaseReceive, "L4", "TCP", fmt.Sprintf("Server recv chunk #%d: %d bytes (total: %d B, ordered)", seq, n, totalBytes))

		written, err := conn.Write(buf[:n])
		if err != nil {
			p.Log(output.PhaseInfo, "L4", "TCP", fmt.Sprintf("Write error: %v", err))
			break
		}
		p.Log(output.PhaseSend, "L4", "TCP", fmt.Sprintf("Server echo chunk #%d: %d bytes", seq, written))
	}

	p.Log(output.PhaseClose, "L4", "TCP", fmt.Sprintf("Connection closed from %s (FIN handshake)", remote))
}
