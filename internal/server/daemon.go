package server

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sonic-ai/sonic/internal/audio"
	"github.com/sonic-ai/sonic/internal/inference"
)

const (
	SockAddr = "/tmp/sonic.sock"
	HTTPPort = 8080
)

func bytesToFloat32Samples(data []byte) ([]float32, error) {
	if len(data)%2 != 0 {
		return nil, fmt.Errorf("audio data length must be multiple of 2 bytes (got %d)", len(data))
	}

	samples := make([]float32, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		audioData := int16(binary.LittleEndian.Uint16(data[i : i+2]))
		samples[i/2] = float32(audioData) / 32768.0
	}

	return samples, nil
}

type Daemon struct {
	config    *DaemonConfig
	engine    *inference.SherpaEngine
	bus       *audio.AudioBus
	httpSrv   *http.Server
	ctx       context.Context
	cancel    context.CancelFunc
	mu        sync.Mutex
	listener  net.Listener
	started   bool
	startTime time.Time
}

type DaemonConfig struct {
	BindAddr string
	Port     int
	Verbose  bool
}

func NewDaemon(config *DaemonConfig, engine *inference.SherpaEngine, bus *audio.AudioBus) *Daemon {
	return &Daemon{
		config:    config,
		engine:    engine,
		bus:       bus,
		started:   false,
		startTime: time.Now(),
	}
}

func (d *Daemon) Start() error {
	if d.started {
		return fmt.Errorf("daemon already started")
	}

	d.ctx, d.cancel = context.WithCancel(context.Background())
	d.started = true
	d.startTime = time.Now()

	// Cleanup old socket
	_ = os.RemoveAll(SockAddr)

	// Create Unix domain socket listener
	l, err := net.Listen("unix", SockAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on socket: %w", err)
	}
	d.listener = l

	// Set proper permissions
	if err := os.Chmod(SockAddr, 0777); err != nil {
		l.Close()
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	d.started = true

	// Start HTTP server for API endpoints
	httpSrv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", d.config.BindAddr, d.config.Port),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		Handler:      d.createHttpHandler(),
	}

	d.httpSrv = httpSrv

	go func() {
		if d.config.Verbose {
			fmt.Printf("HTTP server starting on %s:%d\n", d.config.BindAddr, d.config.Port)
		}
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "HTTP server error: %v\n", err)
		}
	}()

	if d.config.Verbose {
		fmt.Printf("Sonic Daemon listening on %s\n", SockAddr)
	}

	return nil
}

func (d *Daemon) createHttpHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", d.healthHandler)
	mux.HandleFunc("/transcribe", d.transcribeHandler)
	mux.HandleFunc("/transcribe/stream", d.streamHandler)
	mux.HandleFunc("/", d.indexHandler)

	return mux
}

func (d *Daemon) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"service":   "sonic",
		"timestamp": time.Now().Unix(),
		"uptime":    time.Since(d.startTime).String(),
	})
}

func (d *Daemon) transcribeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Request body too large", http.StatusBadRequest)
		return
	}

	samples, err := bytesToFloat32Samples(data)
	if err != nil {
		http.Error(w, "Invalid audio data: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = d.engine.AcceptWaveform(d.ctx, samples)
	if err != nil {
		http.Error(w, "Inference failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	text, err := d.engine.GetText(d.ctx)
	if err != nil {
		http.Error(w, "Transcription failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"text":     text,
		"language": "en-US",
	})
}

func (d *Daemon) streamHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: {\"error\": \"request body too large\"}\n\n")
		flusher.Flush()
		return
	}

	samples, err := bytesToFloat32Samples(data)
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: {\"error\": \"invalid audio data: %v\"}\n\n", err)
		flusher.Flush()
		return
	}

	for i := 0; i < 10; i++ {
		err := d.engine.AcceptWaveform(d.ctx, samples)
		if err == nil {
			text, _ := d.engine.GetText(d.ctx)
			event := fmt.Sprintf("event: transcript\ndata: {\"text\": \"%s\", \"timestamp\": %d}\n\n", text, time.Now().Unix())
			fmt.Fprintf(w, event)
			flusher.Flush()
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func (d *Daemon) indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")

	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Sonic Audio AI Runtime</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
        }
        .endpoint {
            background: #f4f4f4;
            padding: 20px;
            margin: 10px 0;
            border-radius: 5px;
        }
        button {
            background: #4CAF50;
            color: white;
            border: none;
            padding: 10px 20px;
            border-radius: 5px;
            cursor: pointer;
        }
        button:hover {
            background: #45a049;
        }
    </style>
</head>
<body>
    <h1>Sonic Audio AI Runtime</h1>
    <p>Your high-performance local audio inference engine.</p>
    
    <div class="endpoint">
        <h2>Health Check</h2>
        <a href="/health">GET /health</a>
    </div>
    
    <div class="endpoint">
        <h2>Transcribe</h2>
        <p>POST /transcribe</p>
    </div>
    
    <div class="endpoint">
        <h2>Stream</h2>
        <p>POST /transcribe/stream</p>
    </div>
</body>
</html>
`

	w.Write([]byte(tmpl))
}

func (d *Daemon) Stop() error {
	if !d.started {
		return fmt.Errorf("daemon not started")
	}

	d.started = false

	if d.cancel != nil {
		d.cancel()
	}

	if d.listener != nil {
		if err := d.listener.Close(); err != nil {
			return fmt.Errorf("failed to close listener: %w", err)
		}
	}

	if d.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := d.httpSrv.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}
	}

	if err := os.RemoveAll(SockAddr); err != nil {
		return fmt.Errorf("failed to remove socket: %w", err)
	}

	if err := d.engine.Close(); err != nil {
		return fmt.Errorf("failed to close engine: %w", err)
	}

	fmt.Println("Sonic Daemon stopped gracefully")
	return nil
}

func ServeDaemon(engine *inference.SherpaEngine) error {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     HTTPPort,
		Verbose:  false,
	}

	bus := audio.NewAudioBus(32000)
	daemon := NewDaemon(config, engine, bus)

	if err := daemon.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}

	fmt.Println("Sonic Daemon is ready")
	fmt.Printf("API endpoint: http://%s:%d\n", config.BindAddr, config.Port)
	fmt.Printf("Health check: http://%s:%d/health\n", config.BindAddr, config.Port)
	fmt.Printf("Transcribe: POST http://%s:%d/transcribe\n", config.BindAddr, config.Port)
	fmt.Printf("Stream: POST http://%s:%d/transcribe/stream\n", config.BindAddr, config.Port)

	select {}
}

func ServeDaemonWithConfig(engine *inference.SherpaEngine, config *DaemonConfig) error {
	bus := audio.NewAudioBus(32000)
	daemon := NewDaemon(config, engine, bus)

	if err := daemon.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}

	return nil
}

func WaitForDaemon(started chan bool, timeout time.Duration) bool {
	client := http.Client{Timeout: 10 * time.Second}

	for i := 0; i < int(timeout); i++ {
		url := fmt.Sprintf("http://127.0.0.1:%d/health", HTTPPort)
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			started <- true
			return true
		}
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}

	started <- false
	return false
}

type DaemonCommand struct {
	net.Conn
	bus    *audio.AudioBus
	engine *inference.SherpaEngine
}

func StartDaemon(bus *audio.AudioBus, engine *inference.SherpaEngine) {
	_ = os.RemoveAll(SockAddr)

	l, err := net.Listen("unix", SockAddr)
	if err != nil {
		panic(err)
	}
	defer l.Close()

	fmt.Println("Sonic Daemon listening on", SockAddr)

	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		go handleCommand(conn, bus, engine)
	}
}

func handleCommand(c net.Conn, bus *audio.AudioBus, engine *inference.SherpaEngine) {
	defer c.Close()
	scanner := bufio.NewScanner(c)
	for scanner.Scan() {
		cmd := scanner.Text()
		switch cmd {
		case "START":
			fmt.Println("CLI requested: START")
			go func() {
				ticker := time.NewTicker(100 * time.Millisecond)
				defer ticker.Stop()
				for range ticker.C {
					samples := bus.Pop()
					if len(samples) > 0 {
						engine.AcceptWaveform(context.Background(), samples)
					}
				}
			}()
			c.Write([]byte("STARTED\n"))
		case "STATUS":
			status := fmt.Sprintf("Engine: CPU | Bus: %d%% Full\n", len(bus.Pop())*100/32000)
			c.Write([]byte(status))
		}
	}
}
