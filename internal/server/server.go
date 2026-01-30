package server

import (
	"context"
	"encoding/json"
	"errors" // Added missing import
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

var (
	ErrInvalidConfig     = errors.New("invalid configuration")
	ErrServiceNotStarted = errors.New("service not started")
)

// ... (Config and Service structs remain the same)

func (s *Service) Serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/v1/audio/transcriptions", s.transcriptionHandler)
	mux.HandleFunc("/api/stream", s.streamHandler)

	// Single source of truth for server config
	s.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.BindAddr, s.config.Port),
		Handler:      mux,
		ReadTimeout:  1 * time.Hour,  // Long lived for streams
		WriteTimeout: 1 * time.Hour, 
	}

	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	s.listener = listener

	if s.config.Verbose {
		fmt.Printf("🔊 Sonic server ready on %s\n", s.server.Addr)
	}

	return s.server.Serve(s.listener)
}

func (s *Service) streamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher.Flush()

	// Context-aware streaming
	ctx := r.Context()

	// This is where Sonic's "Audio Bus" will eventually pipe data
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if s.config.Debug {
				fmt.Println("Client disconnected from stream")
			}
			return
		case t := <-ticker.C:
			// Mocking the event flow
			fmt.Fprintf(w, "data: {\"status\":\"partial\", \"ts\":%d, \"text\":\"...\"}\n\n", t.Unix())
			flusher.Flush()
		}
	}
}

// NOTE: PackModel and RunModel should probably take arguments 
// passed from main.go rather than parsing flags again.
func (s *Service) PackModel(name string, output string, files []string) error {
    fmt.Printf("📦 Packaging %d files into bundle: %s\n", len(files), output)
    return nil
}