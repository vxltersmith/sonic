package api

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
	
	"github.com/sonic-ai/sonic/internal/inference"
)

// TranscriptionRequest represents the OpenAI Whisper API compatible request
type TranscriptionRequest struct {
	File         *multipart.FileHeader `form:"file"`
	Model        string                 `form:"model"`
	Language     string                 `form:"language"`
	ResponseFormat string               `form:"response_format"`
	Temperature  float32                `form:"temperature"`
}

// TranscriptionResponse represents the OpenAI Whisper API compatible response
type TranscriptionResponse struct {
	Text        string                  `json:"text"`
	Language    string                  `json:"language,omitempty"`
	Duration    float64                 `json:"duration,omitempty"`
	Timestamps  []TimestampedChunk      `json:"timestamps,omitempty"`
	Chunks      []TranscriptionChunk    `json:"chunks,omitempty"`
}

// TimestampedChunk represents a chunk of audio with its transcription and timestamps
type TimestampedChunk struct {
	Text    string  `json:"text"`
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Channels []int   `json:"channels,omitempty"`
}

// TranscriptionChunk represents a simplified chunk for OpenAI API compatibility
type TranscriptionChunk struct {
	Text string `json:"text"`
	Start float64 `json:"start"`
	End float64 `json:"end"`
}

// TranscribeHandler handles transcriptions endpoint for OpenAI Whisper API compatibility
func TranscribeHandler(w http.ResponseWriter, r *http.Request, engine *inference.SherpaEngine) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get form parameters
	model := r.FormValue("model")
	if model == "" {
		model = "whisper-1"
	}

	// Open uploaded file
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read the file content
	content, err := readFileToBytes(file)
	if err != nil {
		http.Error(w, "Failed to read file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Simulate processing (in real implementation, this would process through engine)
	result := processAudio(content)

	// Determine language if requested
	language := r.FormValue("language")
	if language == "" {
		language = result.Language
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	
	// Marshal and send response
	response := TranscriptionResponse{
		Text:       result.Text,
		Language:   language,
		Duration:   result.Duration,
		Timestamps: result.Timestamps,
		Chunks:     result.Chunks,
	}

	json.NewEncoder(w).Encode(response)
}

// readFileToBytes reads a file to byte slice
func readFileToBytes(file multipart.File) ([]byte, error) {
	const maxBytes = 50 << 20 // 50MB limit
	content := make([]byte, 0, maxBytes)
	
	buf := make([]byte, 32*1024)
	for {
		n, err := file.Read(buf)
		if n > 0 {
			content = append(content, buf[:n]...)
			if len(content) >= maxBytes {
				break
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	
	return content, nil
}

// processAudio mocks audio processing (implement with real inference)
func processAudio(audio []byte) *TranscriptionResponse {
	return &TranscriptionResponse{
		Text:    "This is a demo transcription from Sonic. In a production environment, this would use the Sherpa-ONNX engine to transcribe the audio.",
		Duration:    float64(len(audio)) / 16000.0,
		Language:   "en-US",
		Timestamps:  []TimestampedChunk{
			{
				Text:    "This is a demo transcription from Sonic",
				Start:   0.0,
				End:     4.5,
			},
			{
				Text:    "In a production environment, this would use the Sherpa-ONNX engine",
				Start:   4.5,
				End:     10.0,
			},
		},
		Chunks: []TranscriptionChunk{
			{
				Text: "This is a demo transcription from Sonic",
				Start: 0.0,
				End:   4.5,
			},
			{
				Text: "In a production environment, this would use the Sherpa-ONNX engine",
				Start: 4.5,
				End:   10.0,
			},
		},
	}
}

// StreamingTranscribeHandler handles streaming transcriptions
func StreamingTranscribeHandler(w http.ResponseWriter, r *http.Request, engine *inference.SherpaEngine) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check for SSE or WebSocket support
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
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	chunkCount := 0
	for {
		select {
		case <-ctx.Done():
			if r.Context().Value("verbose").(bool) {
				fmt.Println("Client disconnected from streaming")
			}
			return
		case t := <-ticker.C:
			chunkCount++
			
			// Send progress event
			fmt.Fprintf(w, "data: {\"status\":\"processing\", \"chunk\":%d, \"progress\":%f}\n\n", chunkCount, float64(chunkCount)/10.0)
			flusher.Flush()
			
			if chunkCount >= 10 {
				fmt.Fprintf(w, "data: {\"status\":\"complete\", \"text\":\"This is a streaming transcription from Sonic\"}\n\n", chunkCount)
				flusher.Flush()
				return
			}
		}
	}
}