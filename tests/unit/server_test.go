package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestDaemon_StartStop(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8080,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)

	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}

	if !daemon.started {
		t.Fatal("Daemon should be marked as started")
	}

	if err := daemon.Stop(); err != nil {
		t.Fatalf("Failed to stop daemon: %v", err)
	}
}

func TestDaemon_DoubleStart(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8080,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)

	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}

	if err := daemon.Start(); err == nil {
		t.Fatal("Daemon should not start twice")
	}

	if err := daemon.Stop(); err != nil {
		t.Fatalf("Failed to stop daemon: %v", err)
	}
}

func TestDaemon_DoubleStop(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8080,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)

	if err := daemon.Stop(); err == nil {
		t.Fatal("Daemon should not stop if not started")
	}
}

func TestDaemon_CleanupSocket(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8081,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)

	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}

	if _, err := os.Stat(SockAddr); err != nil {
		t.Fatalf("Socket file should exist: %v", err)
	}

	if err := daemon.Stop(); err != nil {
		t.Fatalf("Failed to stop daemon: %v", err)
	}

	if _, err := os.Stat(SockAddr); err == nil {
		t.Fatal("Socket file should be removed after stop")
	}
}

func TestHealthHandler(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8082,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)
	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}
	defer daemon.Stop()

	time.Sleep(100 * time.Millisecond)

	req := httptest.NewRequest("GET", "http://127.0.0.1:8082/health", nil)
	w := httptest.NewRecorder()

	daemon.healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type to be application/json")
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status to be healthy")
	}
}

func TestTranscribeHandler(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8083,
		Verbose:  false,
	}

	engine := &mockInferenceEngine{}
	daemon := NewDaemon(config, engine, nil)
	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}
	defer daemon.Stop()

	time.Sleep(100 * time.Millisecond)

	formData := make(url.Values)
	formData.Set("audio", "some-audio-data")

	req := httptest.NewRequest("POST", "http://127.0.0.1:8083/transcribe", nil)
	req.Body = io.NopCloser(nil)
	w := httptest.NewRecorder()

	daemon.transcribeHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestIndexHandler(t *testing.T) {
	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8084,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)
	if err := daemon.Start(); err != nil {
		t.Fatalf("Failed to start daemon: %v", err)
	}
	defer daemon.Stop()

	time.Sleep(100 * time.Millisecond)

	req := httptest.NewRequest("GET", "http://127.0.0.1:8084/", nil)
	w := httptest.NewRecorder()

	daemon.indexHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	content := w.Body.String()
	if content == "" {
		t.Error("Expected content in response")
	}
}

func TestWaitForDaemon(t *testing.T) {
	started := make(chan bool, 1)

	config := &DaemonConfig{
		BindAddr: "127.0.0.1",
		Port:     8085,
		Verbose:  false,
	}

	daemon := NewDaemon(config, nil, nil)
	daemon.started = true

	go func() {
		if err := daemon.Wait(); err != nil {
			t.Errorf("Wait error: %v", err)
		}
	}()

	if !daemon.waitForDaemon(started, 2*time.Second) {
		t.Error("Failed to wait for daemon")
	}

	close(started)
}

type mockInferenceEngine struct{}

func (m *mockInferenceEngine) AcceptWaveform(ctx context.Context, samples []int32) error {
	return nil
}

func (m *mockInferenceEngine) GetText(ctx context.Context) (string, error) {
	return "test transcription", nil
}

func (m *mockInferenceEngine) Close() error {
	return nil
}