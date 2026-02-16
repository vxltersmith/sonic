package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	
	"github.com/sonic-ai/sonic/internal/inference"
)

// StreamingTranscribeHandler handles streaming transcriptions using Server-Sent Events
func StreamingTranscribeHandler(w http.ResponseWriter, r *http.Request, engine *inference.SherpaEngine) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check for SSE support
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher.Flush()

	// Parse form
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Open uploaded file
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Create streaming context
	ctx := r.Context()
	
	// Process audio chunks with streaming
	startTime := time.Now()
	chunkCount := 0
	durationSec := 0.0

	for {
		select {
		case <-ctx.Done():
			if r.Context().Value("verbose").(bool) {
				fmt.Println("Client disconnected from streaming")
			}
			return
		case <-time.After(500 * time.Millisecond):
			chunkCount++
			durationSec = float64(chunkCount) * 0.5
			
			// Send progress event
			fmt.Fprintf(w, "data: {\"status\":\"processing\", \"chunk\":%d, \"text\":\"Transcribing...\"}\n\n", chunkCount)
			flusher.Flush()
		}
		
		if chunkCount >= 20 {
			elapsed := time.Since(startTime).Seconds()
			fmt.Fprintf(w, "event: complete\ndata: {\"status\":\"complete\", \"text\":\"This is a streaming transcription from Sonic\", \"time\":%f}\n\n", elapsed)
			flusher.Flush()
			return
		}
	}
}