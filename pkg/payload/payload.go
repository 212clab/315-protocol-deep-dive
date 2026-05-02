package payload

// Standard payload sizes for benchmarks
const (
	Small  = 64    // fits single packet
	Medium = 1024  // typical request
	Large  = 65536 // tests fragmentation/flow control
)

// Generate returns a deterministic byte slice of the given size.
// Used by all protocols so benchmark comparisons use identical data.
func Generate(sizeBytes int) []byte {
	data := make([]byte, sizeBytes)
	for i := range data {
		data[i] = byte(i % 256)
	}
	return data
}
