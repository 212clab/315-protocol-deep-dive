package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/212clab/315-protocol-deep-dive/benchmark"
)

// StartDashboard serves the web UI and API
func StartDashboard(addr string, staticDir string, resultsFile string) error {
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve index.html at root
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, staticDir+"/index.html")
	})

	// API: get latest results
	mux.HandleFunc("/api/results", func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(resultsFile)
		if err != nil {
			http.Error(w, "No results yet. Run a benchmark first.", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})

	// API: run benchmark (SSE for progress)
	mux.HandleFunc("/api/benchmark", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}

		payloadSize := 1024
		iterations := 100
		if v := r.URL.Query().Get("payload"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				payloadSize = n
			}
		}
		if v := r.URL.Query().Get("iterations"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				iterations = n
			}
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
			return
		}

		cfg := benchmark.Config{
			Iterations:  iterations,
			PayloadSize: payloadSize,
		}

		report, err := benchmark.Run(cfg, func(protocol string, current, total int) {
			event := map[string]interface{}{
				"type":     "progress",
				"protocol": protocol,
				"current":  current,
				"total":    total,
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		})

		if err != nil {
			event := map[string]interface{}{"type": "error", "message": err.Error()}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
			return
		}

		// Save results
		data, _ := json.MarshalIndent(report, "", "  ")
		os.WriteFile(resultsFile, data, 0644)

		// Send final result
		event := map[string]interface{}{"type": "done", "report": report}
		eventData, _ := json.Marshal(event)
		fmt.Fprintf(w, "data: %s\n\n", eventData)
		flusher.Flush()
	})

	fmt.Printf("Dashboard running on http://%s\n", addr)
	return http.ListenAndServe(addr, mux)
}
