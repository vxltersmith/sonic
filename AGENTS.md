# AGENTS.md - Sonic Project Guidelines

## Purpose

This file provides coding guidelines, build commands, and operational instructions for agents working on the Sonic Audio AI Runtime project. Sonic is a lightweight, cross-platform inference engine for local speech-to-text, voice activity detection, and diarization models.

## Build, Lint, and Test Commands

### Development Build

```bash
# Build for Linux/Ubuntu (current platform)
make build

# Build release version with optimizations
make build-release

# Run development build
./build/sonic
```

### Testing

```bash
# Run all tests
make test

# Run with coverage
make test-cover

# Run a specific test file
go test ./tests/ -v -run TestAudioProcessor

# Run specific test function
go test ./tests/ -v -run TestAudioProcessor/TestBasicTranscription

# Run all tests with verbose output
make test-verbose

# Run benchmark tests
go test -bench=. ./pkg/
```

### Linting and Type Checking

```bash
# Run linter for style violations
make lint

# Run type checker (Go)
make typecheck

# Run vet and static analysis
go vet ./...

# Run all checks
make check-all
```

### Development Workflow

```bash
# Initialize development environment
make dev-setup

# Run tests on file change (watch mode)
make dev-watch

# Clean build artifacts and caches
make clean
```

## Code Style Guidelines

### Language and Framework

- **Language**: Go 1.21+ for the main runtime and CLI
- **Target Platform**: Linux/Ubuntu initially, then extend to other platforms
- **Build System**: Standard Go build + CMake for C/C++ extensions (Sherpa-ONNX)

### Import Formatting

```go
// 1. Import groups in order (no blank imports)
import (
    "context"
    "errors"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "github.com/sonic-ai/sonic/internal/audio"
    "github.com/sonic-ai/sonic/pkg/sonicfile"
    "github.com/sonic-ai/sonic/pkg/onnx"
)

// 2. Standard library: direct alphabetically
import (
    "encoding/json"
    "net/http"
    "os"
)

// 3. Third-party: direct alphabetically
import (
    "github.com/klauspost/compress"
    "gopkg.in/yaml.v3"
)

// 4. Local package: grouped at end with alias if needed
import (
    sonicfile "github.com/sonic-ai/sonic/pkg/sonicfile"
    "github.com/sonic-ai/sonic/internal/audio"
)
```

### Code Formatting

```bash
# Format all code
make fmt

# Run gofmt explicitly
go fmt ./...

# Run goimports to fix imports
goimports -w .

# Run go vet
go vet ./...
```

**Rule**: Always run `make fmt` before committing. The CI pipeline will enforce formatting.

### Naming Conventions

#### Package Names

```go
// Good: Short, lowercase, unique
package audio
package inference
package server
pkg sonicfile
pkg onnx

// Bad: Long, complex, capitalized
package AudioProcessor
package InferenceEngine
package SonicFileParser
```

#### Type Names

```go
// Good: PascalCase
type Transcriber struct
type Config struct
type StreamHandler struct {
    id string
}

// Good: Method names
func (c *Transcriber) Transcribe(stream *AudioStream) error

// Bad: lowerCamelCase for types
type transcriber struct
type config struct
type streamHandler struct
```

#### Variable and Function Names

```go
// Good: PascalCase for exported functions
func StartServer(address string) error
func ProcessAudioChunk(buffer []byte) error

// Good: camelCase for unexported variables
var audioBuffer [4096]byte
var maxConcurrency int

// Good: clear, descriptive names
type WhisperDecoder struct {
    silenceThreshold float64
    sampleRate int
}

// Bad: ambiguous names
type Decoder struct {
    x int
    y int
}

// Bad: single-letter variables except in tight loops
for i := range audioStream {
    process(audio[i])
}
```

#### Constants

```go
// Good: UPPER_SNAKE_CASE
const (
    DefaultSampleRate = 16000
    AudioChunkSize = 3200
    MaxConcurrency = 4
)

// Good: typed constants
const (
    MinSampleRate = 8000
    MaxSampleRate = 48000
)

// Bad: unclear names
const (
    x = 16000
    y = 3200
)
```

### Error Handling

```go
// Good: Check error immediately, don't ignore
func LoadModel(path string) (*Model, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, fmt.Errorf("failed to open model: %w", err)
    }
    defer file.Close()

    data, err := io.ReadAll(file)
    if err != nil {
        return nil, fmt.Errorf("failed to read model: %w", err)
    }

    return parseModel(data), nil
}

// Bad: Ignoring error
file, _ := os.Open(path)

// Bad: Silent error
if err := processAudio(data); err != nil {}

// Good: Early return with context
func processRequest(req *Request) error {
    if !req.IsValid() {
        return errors.New("invalid request")
    }
    return doProcessing(req)
}
```

**Rule**: Always check errors. Use `%w` for wrapping. Don't ignore errors.

### Comments

```go
// Good: Clear, concise comments
// Transcriber handles speech-to-text inference using Sherpa-ONNX backend
// ProcessAudioChunk processes a single audio buffer and returns transcript
// It's called from the audio bus pipeline.

// Bad: Trivial comments
// Struct for audio processing
type AudioProcessor struct
```

### Code Organization

```go
// 1. Blank and unused imports at top
// 2. Standard library imports
// 3. Third-party imports
// 4. Local package imports (grouped)

// Function structure:
// 1. Package doc comment
// 2. License if needed
// 3. Imports
// 4. Constants
// 5. Type definitions
// 6. Functions
// 7. Tests

// File structure:
// 1. Package declaration
// 2. Doc comment
// 3. Imports
// 4. Constants
// 5. Types
// 6. Functions
// 7. Embedded files if any
// 8. Tests
```

### Testing Best Practices

```go
// Good: Test file naming
// tests/internal/audio_test.go

// Good: Test structure
package audio

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTranscriber(t *testing.T) {
    t.Run("BasicTranscription", func(t *testing.T) {
        // Arrange
        recorder := NewTranscriber(mockConfig)

        // Act
        result, err := recorder.Process(sampleAudio)

        // Assert
        require.NoError(t, err)
        assert.Equal(t, "Hello world", result.Text)
    })

    // Another test
    t.Run("ErrorHandling", func(t *testing.T) {
        // Test error case
    })
}

// Good: Use test utilities
func BenchmarkTranscriber(b *testing.B) {
    recorder := NewTranscriber(mockConfig)

    for i := 0; i < b.N; i++ {
        recorder.Process(sampleAudio)
    }
}
```

## CLI Interface Design

### Command Structure

```bash
# Core commands
sonic serve          # Start the API server
sonic run <model>    # Run a specific model
sonic list          # List available models
sonic pack          # Package models into .sonic file
sonic version       # Show version info
sonic help          # Show help
```

### Argument Parsing Pattern

```go
import (
    "flag"
    "fmt"
    "os"
)

func main() {
    // Base flags
    debug := flag.Bool("debug", false, "Enable debug logging")
    verbose := flag.Bool("v", false, "Verbose output")

    // Subcommands
    flag.Parse()

    // Version command
    if len(os.Args) > 1 && os.Args[1] == "version" {
        printVersion()
        return
    }

    // Build service
    svc := NewService(*debug, *verbose)

    // Run commands
    if len(flag.Args()) == 0 {
        printHelp()
        return
    }

    switch os.Args[1] {
    case "serve":
        svc.Serve()
    case "run":
        svc.RunModel(flag.Args()[1])
    case "list":
        svc.ListModels()
    case "pack":
        svc.PackModel(flag.Args()[1:])
    default:
        fmt.Printf("Unknown command: %s\n", os.Args[1])
        printHelp()
    }
}
```

## Development Workflow

1. **Pre-commit checks**
   ```bash
   make fmt
   make lint
   make test
   ```

2. **Feature development**
   - Create separate branches
   - Write tests first for new features
   - Update documentation

3. **Fixing bugs**
   - First: Write test that reproduces the bug
   - Then: Fix the bug
   - Verify: All tests pass

4. **Code reviews**
   - Focus on correctness and performance
   - Check naming and error handling
   - Verify tests cover all paths
   - No unused code or imports

## Performance Guidelines

```go
// Good: Use sync.Pool for reusable objects
var audioBufferPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}

// Good: Pre-allocate slices
result := make([]string, 0, 100)

// Good: Avoid unnecessary allocations in loops
for _, item := range items {
    result = append(result, transform(item))
}
```

## Security Considerations

```go
// Good: Validate all inputs
func validateAudio(buffer []byte) error {
    if len(buffer) == 0 {
        return errors.New("empty audio buffer")
    }
    if len(buffer) > MaxBufferSize {
        return errors.New("audio buffer too large")
    }
    return nil
}

// Good: Use context for cancellations
func processAudio(ctx context.Context, data []byte) error {
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        return doProcessing(data)
    }
}
```

## Documentation Comments

Add godoc comments for exported types and functions:

```go
// Package audio provides audio processing capabilities for Sonic.
// It handles audio buffers, resampling, and VAD (voice activity detection).
package audio

// Transcriber is the main struct for speech-to-text inference.
// It uses the Sherpa-ONNX backend and supports streaming STT.
type Transcriber struct {
    silenceThreshold float64
    sampleRate int
    bufferPool sync.Pool
}

// NewTranscriber creates a new Transcriber instance with the given configuration.
// It initializes the Sherpa-ONNX engine and loads the decoder model.
func NewTranscriber(config Config) (*Transcriber, error) {
    // Implementation...
}
```

## CI/CD Integration

```bash
# Makefile targets for CI
.PHONY: check
check:
    gofmt -s -l ./...
    golangci-lint run
    go vet ./...
    go test -race ./...

.PHONY: release
release:
    ./.scripts/release
```

## Additional Resources

- [Go Style Guide](https://go.dev/doc/effective_go)
- [Sherpa-ONNX Documentation](https://k2-fsa.github.io/sherpa/onnx/)
- [OpenAI Whisper API docs](https://platform.openai.com/docs/api-reference/audio)

## Common Pitfalls to Avoid

1. ❌ Ignoring errors — always check and handle
2. ❌ Silent panics — use errors instead
3. ❌ Global variables — prefer dependency injection
4. ❌ Dead code — remove unused imports and functions
5. ❌ Inconsistent formatting — run make fmt
6. ❌ Missing tests — write tests for new code
7. ❌ No commit messages — follow conventional commits

## Agent Responsibilities

- **Correctness**: Ensure code works and handles errors
- **Performance**: Avoid unnecessary allocations and blocking
- **Clarity**: Use meaningful names and clear code structure
- **Testing**: Write tests for all functionality
- **Documentation**: Update docs when changing behavior
- **Consistency**: Follow coding style guidelines

Remember: This is infrastructure code. Reliability and maintainability are paramount.