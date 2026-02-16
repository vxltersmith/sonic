package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/sonic-ai/sonic/internal/inference"
)

var (
	ErrInvalidConfig     = errors.New("invalid configuration")
	ErrServiceNotStarted = errors.New("service not started")
)

type Config struct {
	BindAddr string
	Port     int
	Verbose  bool
	Debug    bool
}

type Service struct {
	config  *Config
	engine  *inference.SherpaEngine
	listener net.Listener
	server   *http.Server
}

func NewService(config *Config, engine *inference.SherpaEngine) *Service {
	return &Service{
		config: config,
		engine: engine,
	}
}

func (s *Service) Serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/v1/audio/transcriptions", s.transcriptionHandler)
	mux.HandleFunc("/api/stream", s.streamHandler)

	s.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", s.config.BindAddr, s.config.Port),
		Handler:      mux,
		ReadTimeout:  1 * time.Hour,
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

func (s *Service) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"service": "sonic",
		"timestamp":   time.Now().Unix(),
	})
}

func (s *Service) transcriptionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.engine == nil {
		http.Error(w, "Engine not initialized", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "request body too large", http.StatusBadRequest)
		return
	}

	samples, err := bytesToFloat32Samples(data)
	if err != nil {
		http.Error(w, "invalid audio data: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = s.engine.AcceptWaveform(r.Context(), samples)
	if err != nil {
		http.Error(w, "inference failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	text, err := s.engine.GetText(r.Context())
	if err != nil {
		http.Error(w, "transcription failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"text":        text,
		"language":    "en-US",
		"duration":    0,
	})
}

func (s *Service) streamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher.Flush()

	ctx := r.Context()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if s.config.Debug {
				fmt.Println("client disconnected from stream")
			}
			return
		case t := <-ticker.C:
			fmt.Fprintf(w, "data: {\"status\":\"partial\", \"ts\":%d, \"text\":\"...\"}\n\n", t.Unix())
			flusher.Flush()
		}
	}
}

func (s *Service) PackModel(name string, output string, files []string) error {
	fmt.Printf("📦 Packaging %d files into bundle: %s\n", len(files), output)
	return nil
}