package output

import (
	"fmt"
	"sync"
	"time"

	"github.com/fatih/color"
)

// Phase represents a protocol interaction phase
type Phase string

const (
	PhaseHandshake Phase = "HANDSHAKE"
	PhaseSend      Phase = "SEND"
	PhaseReceive   Phase = "RECV"
	PhaseClose     Phase = "CLOSE"
	PhaseInfo      Phase = "INFO"
)

// Stats holds timing summary for a protocol run
type Stats struct {
	Protocol      string
	Layer         string
	TotalTime     time.Duration
	ConnSetup     time.Duration
	DataTransfer  time.Duration
	BytesSent     int
	BytesReceived int
	Messages      int
}

// Printer formats protocol events to the terminal with color and timing
type Printer struct {
	start  time.Time
	mu     sync.Mutex
	silent bool
}

// New creates a new Printer with the current time as start
func New() *Printer {
	return &Printer{start: time.Now()}
}

// NewSilent creates a Printer that produces no output (for benchmarks)
func NewSilent() *Printer {
	return &Printer{start: time.Now(), silent: true}
}

// Reset resets the start time
func (p *Printer) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.start = time.Now()
}

// Log prints a protocol event with timing, phase, and color
func (p *Printer) Log(phase Phase, layer, protocol, msg string, detail ...string) {
	if p.silent {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	elapsed := time.Since(p.start)
	ms := float64(elapsed.Microseconds()) / 1000.0

	timeStr := fmt.Sprintf("[%8.3fms]", ms)
	layerProto := fmt.Sprintf("%s/%-6s", layer, protocol)

	var arrow string
	var phaseColor *color.Color

	switch phase {
	case PhaseHandshake:
		phaseColor = color.New(color.FgCyan)
		arrow = ""
	case PhaseSend:
		phaseColor = color.New(color.FgGreen)
		arrow = "→ "
	case PhaseReceive:
		phaseColor = color.New(color.FgYellow)
		arrow = "← "
	case PhaseClose:
		phaseColor = color.New(color.FgRed)
		arrow = ""
	case PhaseInfo:
		phaseColor = color.New(color.FgWhite, color.Faint)
		arrow = ""
	}

	dimTime := color.New(color.FgWhite, color.Faint)
	boldLayerProto := color.New(color.FgWhite, color.Bold)

	dimTime.Printf("%s ", timeStr)
	boldLayerProto.Printf("%-10s ", layerProto)
	phaseColor.Printf("%-10s ", string(phase))
	fmt.Printf("%s%s", arrow, msg)

	if len(detail) > 0 && detail[0] != "" {
		dim := color.New(color.FgWhite, color.Faint)
		dim.Printf("  %s", detail[0])
	}
	fmt.Println()
}

// LogBytes prints a protocol event with hex dump of data
func (p *Printer) LogBytes(phase Phase, layer, protocol, msg string, data []byte) {
	hexStr := fmt.Sprintf("[% X]", data)
	if len(data) > 16 {
		hexStr = fmt.Sprintf("[% X ...]", data[:16])
	}
	p.Log(phase, layer, protocol, msg, hexStr)
}

// Section prints a horizontal divider with title
func (p *Printer) Section(title string) {
	if p.silent {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	fmt.Println()
	c := color.New(color.FgCyan, color.Bold)
	line := "══════════════════════════════════════════════════════"
	c.Println(line)
	c.Printf("  %s\n", title)
	c.Println(line)
	fmt.Println()
}

// Summary prints a timing summary box
func (p *Printer) Summary(stats Stats) {
	if p.silent {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	fmt.Println()
	header := color.New(color.FgGreen, color.Bold)
	label := color.New(color.FgWhite, color.Bold)
	value := color.New(color.FgWhite)

	header.Printf("  ── %s/%s Summary ──\n", stats.Layer, stats.Protocol)

	printRow := func(l, v string) {
		label.Printf("  %-20s", l)
		value.Printf("%s\n", v)
	}

	printRow("Total Time:", formatDuration(stats.TotalTime))
	printRow("Conn Setup:", formatDuration(stats.ConnSetup))
	printRow("Data Transfer:", formatDuration(stats.DataTransfer))
	printRow("Bytes Sent:", fmt.Sprintf("%d B", stats.BytesSent))
	printRow("Bytes Received:", fmt.Sprintf("%d B", stats.BytesReceived))
	printRow("Messages:", fmt.Sprintf("%d", stats.Messages))
	fmt.Println()
}

func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.3f µs", float64(d.Nanoseconds())/1000.0)
	}
	return fmt.Sprintf("%.3f ms", float64(d.Microseconds())/1000.0)
}
