# AGENTS.md - Sonic Project Guidelines

## Purpose
Sonic is a lightweight, cross-platform inference engine for local speech-to-text, voice activity detection, and diarization models. This document provides coding guidelines and operational instructions for agents working on the project.

## Build, Lint, and Test Commands

```bash
# Build application
make build

# Build quickly (without running tests first)
make quick-build

# Run all tests with coverage
make test

# Run quick tests
make test-short

# Run tests with HTML coverage report
make test-html

# Run specific test file
go test ./tests/ -v -run TestAudioProcessor

# Run specific test function
go test ./tests/ -v -run TestAudioProcessor/TestBasicTranscription

# Apply code formatting
make fmt
make goimports

# Run static analysis
make vet
make lint

# Run full CI checks
make ci

# Clean build artifacts
make clean

# Run benchmarks
make benchmark

# Run integration tests
make integration
```

## Code Style Guidelines

### Import Formatting
- Standard library imports: alphabetically ordered, grouped at top
- Third-party imports: alphabetically ordered
- Local package imports: grouped at end
- Use `goimports -w .` after making changes

### Code Formatting
Always run `make fmt` and `make goimports` before committing.

### Naming Conventions
- **Package names**: Short, lowercase, unique (e.g., `audio`, `inference`, `server`)
- **Type names**: PascalCase (e.g., `Transcriber`, `Config`, `StreamHandler`)
- **Functions**: PascalCase for exported, camelCase for unexported
- **Constants**: UPPER_SNAKE_CASE (e.g., `DefaultSampleRate = 16000`, `MaxConcurrency = 4`)
- **Variables**: camelCase (e.g., `configPath`, `engineConfig`)
- **Private types**: lowercase first letter (e.g., `config`, `service`)

### Error Handling
**Rule**: Always check errors. Never ignore them.

Check errors immediately and use `%w` for wrapping:
```go
func LoadModel(path string) (*Model, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, fmt.Errorf("failed to open model: %w", err)
    }
    defer file.Close()
    return parseModel(data), nil
}
```

Define custom errors with context:
```go
var (
    ErrInvalidConfig     = errors.New("invalid configuration")
    ErrServiceNotStarted = errors.New("service not started")
)
```

### Code Organization
Exported types and functions must start with capital letters. No blank imports. Use `defer` statements for cleanup.

### HTTP Handler Patterns
```go
func (s *Service) transcribeHandler(w http.ResponseWriter, r *http.Request) {
    // Method validation
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // Size limit
    r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024)
    data, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "request body too large", http.StatusBadRequest)
        return
    }

    // Business logic with proper error handling
    result, err := processRequest(data)
    if err != nil {
        http.Error(w, "processing failed: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}
```

### Context Usage
Pass context through handlers and use for cancellation propagation:
```go
func (s *Service) handleRequest(ctx context.Context, data []byte) error {
    // Use ctx for timeout/cancellation
    return s.engine.Process(ctx, data)
}
```

### Service Constructor Pattern
Use constructor functions for proper initialization:
```go
type Service struct {
    config *Config
    engine *inference.Engine
}

func NewService(config *Config, engine *inference.Engine) *Service {
    return &Service{
        config: config,
        engine: engine,
    }
}
```

## Testing Best Practices

### Test Structure
- Write tests for all new code
- Test critical paths first
- Use descriptive test names with `t.Run()` for subtests
- Use `httptest` for HTTP testing with test doubles

### HTTP Testing Pattern
```go
func TestTranscribeHandler(t *testing.T) {
    config := &Config{Port: 8080, Verbose: false}
    daemon := NewDaemon(config, engine, nil)
    if err := daemon.Start(); err != nil {
        t.Fatalf("Failed to start daemon: %v", err)
    }
    defer daemon.Stop()

    req := httptest.NewRequest("POST", "/transcribe", body)
    w := httptest.NewRecorder()

    daemon.transcribeHandler(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", w.Code)
    }
}
```

### Mock Pattern for Dependencies
Define mock dependencies in test files:
```go
type mockInferenceEngine struct{}

func (m *mockInferenceEngine) AcceptWaveform(ctx context.Context, samples []float32) error {
    return nil
}

func (m *mockInferenceEngine) GetText(ctx context.Context) (string, error) {
    return "test transcription", nil
}
```

### Testing Utilities
- Use `t.Fatalf` for test setup failures that should stop the test
- Use `t.Fatal` for assertion failures that should stop the test
- Use `t.Errorf` for assertions that should be logged but allow test to continue
- Use `defer` for cleanup in tests
- Use `time.Sleep` sparingly; prefer channel-based synchronization

## CLI Interface

```bash
sonic serve [options]           # Start the API server
sonic list [options]            # List available models in sonicfile
sonic pack [options] <output>   # Package models into .sonic file
sonic status [options]          # Check Sonic daemon status
sonic version                   # Show version info
sonic run [model]               # Run a Sonic deployment
sonic pull [url] [output]       # Pull sonicfile and assets from URL
sonic egg <output-file>         # Build egg packages and pack models
sonic registry                  # Manage local registry operations
    |-> pull <egg-name>         # Pull egg from local registry
    |-> search [query]          # Search for eggs in local registry
    |-> tags [repo]             # List tags for registry
sonic help                      # Show help
```

### Options
```
--config string   Path to sonicfile config (default: "sonic.yaml")
--model string    Model to load from sonicfile
--port int        Port number for server (default: 8080)
--host string     Bind address (default: "127.0.0.1")
--verbose / -v    Enable verbose output
--debug           Enable debug logging
```

## Architecture Patterns

### Service Layer
Service structs hold configuration and dependencies:
```go
type Service struct {
    config   *Config
    engine   *inference.Engine
    listener net.Listener
    server   *http.Server
}
```

### Concurrency Patterns
- Use `select` with channels for timeouts and cancellation
- Use `time.Ticker` for periodic operations
- Use `defer` with `Stop()` for cleanup

### HTTP Server Setup
```go
func (s *Service) Serve() error {
    mux := http.NewServeMux()
    mux.HandleFunc("/health", s.healthHandler)
    mux.HandleFunc("/v1/audio/transcriptions", s.transcriptionHandler)
    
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

    return s.server.Serve(listener)
}
```

## Development Workflow
1. Format all code before commit (`make fmt`, `make goimports`)
2. Write tests before fixing bugs (test-driven development)
3. Follow Go documentation standards for exported entities
4. Run `make lint` before submitting changes
5. Ensure reliability and maintainability in infrastructure code

**Principle**: This is infrastructure code. Reliability and maintainability are paramount.

## Key Design Decisions

### Error Reporting
- Use descriptive error messages with context
- Wrap errors using `%w` format to preserve error chains
- Return specific error types for expected failure cases

### Type Safety
- Use strong typing for configuration
- Create dedicated types for domain concepts
- Use pointers for optional/null values

### Resource Management
- Always use `defer` for cleanup
- Close file handles, network connections, and listeners
- Use context.Context for cancellation propagation

### API Design
- RESTful endpoints for stateless operations
- `/health` for health checks
- `/v1/audio/transcriptions` for transcription requests
- Use proper HTTP status codes and Content-Type headers
