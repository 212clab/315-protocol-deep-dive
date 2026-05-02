package icmp

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"net"
	"os"
	"time"

	"github.com/212clab/315-protocol-deep-dive/pkg/output"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// PingResult holds one ping measurement
type PingResult struct {
	Seq      int
	TTL      int
	RTT      time.Duration
	Bytes    int
	TimedOut bool
}

// Ping sends count ICMP echo requests to target.
// Demonstrates: no handshake, raw ICMP header, TTL, round-trip timing.
func Ping(p *output.Printer, target string, count int, timeout time.Duration) ([]PingResult, error) {
	// Resolve target
	dst, err := net.ResolveIPAddr("ip4", target)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", target, err)
	}

	p.Log(output.PhaseInfo, "L3", "ICMP", fmt.Sprintf("Target: %s (%s)", target, dst.String()))
	p.Log(output.PhaseInfo, "L3", "ICMP", "No connection setup needed — sending immediately")

	// Try privileged raw socket first, fall back to unprivileged (udp4)
	conn, network, err := openICMP()
	if err != nil {
		return nil, fmt.Errorf("icmp listen: %w", err)
	}
	defer conn.Close()

	p.Log(output.PhaseInfo, "L3", "ICMP", fmt.Sprintf("Using %s socket (privileged=%v)", network, network == "ip4:icmp"))

	id := rand.Intn(0xFFFF)
	results := make([]PingResult, 0, count)

	for seq := 1; seq <= count; seq++ {
		result, err := pingOnce(p, conn, network, dst, id, seq, timeout)
		if err != nil {
			p.Log(output.PhaseInfo, "L3", "ICMP", fmt.Sprintf("Error on seq=%d: %v", seq, err))
			continue
		}
		results = append(results, result)

		if seq < count {
			time.Sleep(100 * time.Millisecond) // small delay between pings
		}
	}

	return results, nil
}

func openICMP() (*icmp.PacketConn, string, error) {
	// Try unprivileged (udp4) first — works on macOS without sudo
	conn, err := icmp.ListenPacket("udp4", "")
	if err == nil {
		return conn, "udp4", nil
	}

	// Fall back to privileged raw socket (requires sudo)
	conn, err = icmp.ListenPacket("ip4:icmp", "")
	if err != nil {
		return nil, "", fmt.Errorf("both udp4 and ip4:icmp failed: %w", err)
	}
	return conn, "ip4:icmp", nil
}

func pingOnce(p *output.Printer, conn *icmp.PacketConn, network string, dst *net.IPAddr, id, seq int, timeout time.Duration) (PingResult, error) {
	// Build ICMP Echo Request
	msg := &icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   id,
			Seq:  seq,
			Data: buildPingPayload(seq),
		},
	}

	msgBytes, err := msg.Marshal(nil)
	if err != nil {
		return PingResult{}, fmt.Errorf("marshal: %w", err)
	}

	// Log the raw ICMP header bytes
	headerHex := formatICMPHeader(msgBytes)
	p.LogBytes(output.PhaseSend, "L3", "ICMP",
		fmt.Sprintf("Echo Request seq=%d id=0x%04X (%d bytes)", seq, id, len(msgBytes)),
		msgBytes[:8])
	p.Log(output.PhaseInfo, "L3", "ICMP",
		fmt.Sprintf("  ICMP Header: %s", headerHex))

	// Send
	start := time.Now()
	var destAddr net.Addr
	if network == "udp4" {
		destAddr = &net.UDPAddr{IP: dst.IP}
	} else {
		destAddr = dst
	}

	if _, err := conn.WriteTo(msgBytes, destAddr); err != nil {
		return PingResult{}, fmt.Errorf("write: %w", err)
	}

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(timeout))

	// Read reply
	reply := make([]byte, 1500)
	n, _, err := conn.ReadFrom(reply)
	rtt := time.Since(start)

	if err != nil {
		if os.IsTimeout(err) {
			p.Log(output.PhaseInfo, "L3", "ICMP", fmt.Sprintf("seq=%d: Request timed out", seq))
			return PingResult{Seq: seq, TimedOut: true}, nil
		}
		return PingResult{}, fmt.Errorf("read: %w", err)
	}

	// Parse reply
	replyMsg, err := icmp.ParseMessage(ipv4.ICMPTypeEchoReply.Protocol(), reply[:n])
	if err != nil {
		return PingResult{}, fmt.Errorf("parse reply: %w", err)
	}

	ttl := 0 // TTL not easily accessible via unprivileged socket
	if network == "ip4:icmp" && n > 8 {
		// In raw socket mode, we can extract TTL from IP header
		ttl = int(reply[8]) // simplified — actual position depends on platform
	}

	result := PingResult{
		Seq:   seq,
		TTL:   ttl,
		RTT:   rtt,
		Bytes: n,
	}

	p.Log(output.PhaseReceive, "L3", "ICMP",
		fmt.Sprintf("Echo Reply seq=%d RTT=%s bytes=%d type=%v",
			seq, rtt, n, replyMsg.Type))

	return result, nil
}

// buildPingPayload creates a small payload with a timestamp
func buildPingPayload(seq int) []byte {
	payload := make([]byte, 56) // standard ping size
	binary.BigEndian.PutUint64(payload, uint64(time.Now().UnixNano()))
	binary.BigEndian.PutUint32(payload[8:], uint32(seq))
	return payload
}

// formatICMPHeader returns a human-readable breakdown of the ICMP header
func formatICMPHeader(data []byte) string {
	if len(data) < 8 {
		return fmt.Sprintf("% X", data)
	}
	typ := data[0]
	code := data[1]
	checksum := binary.BigEndian.Uint16(data[2:4])
	id := binary.BigEndian.Uint16(data[4:6])
	seq := binary.BigEndian.Uint16(data[6:8])
	return fmt.Sprintf("Type=%d Code=%d Checksum=0x%04X ID=0x%04X Seq=%d", typ, code, checksum, id, seq)
}
