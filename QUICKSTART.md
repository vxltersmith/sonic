# Sonic Quick Start Plan

## Phase 1: Fix Critical Compilation Errors (1-2 hours)

The codebase has several critical issues that need to be fixed before any implementation can proceed:

### 1. Fix `cmd/sonic/main.go`
- **Line 15-29**: This is the main entry point for CLI commands
- **Line 77**: Remove duplicate `main()` function - it's causing a redeclaration error
- **Line 59-75**: Implement `NewService()` function properly
  ```go
  type Config struct {
      Port int
      Debug bool
  }

  type Service struct {
      config Config
      engine *inference.SherpaEngine
  }

  func NewService(config Config) (*Service, error) {
      engine, err := inference.NewSherpaEngine()
      if err != nil {
          return nil, err
      }
      return &Service{config, engine}, nil
  }
  ```

### 2. Add Missing Methods to `internal/inference/simple.go`
Add these methods that are being called in main.go:
```go
func (e *SherpaEngine) GetText() string {
    return ""
}
```

### 3. Add Missing Imports
In `cmd/sonic/main.go`, add:
```go
import "time"
```

### 4. Fix `internal/inference/sherpa.go` 
Update include to match directory structure:
```c
#include "../../sherpa-onnx/c-api/c-api.h" // or use proper paths
```

### 5. Remove Unused Imports
In `internal/server/daemon.go`, remove unused `context` import or remove from code.

### 6. Create `pkg/sonicfile/sonicfile.go` 
Skeleton implementation (currently undefined):
```go
package sonicfile

type Sonicfile struct {
    Pipeline struct {
        SampleRate int
    }
    Assets map[string]string
}
```

## Phase 2: Build and Test (1 hour)

```bash
# Fix all compilation errors first
go build ./...

# If it builds, run tests
go test ./...
```

## Phase 3: Basic CLI Working (2-3 hours)

Test that the commands work:
```bash
# Test basic build
./sonic --help

# Test version
./sonic version

# Test status (requires daemon running)
./sonic status
```

## Phase 4: Start Simple HTTP Server (3-4 hours)

```bash
# Start server
./sonic serve --port 8080 --model models/conformer-ru-fast

# In another terminal, test health check
curl http://localhost:8080/health
```

## Phase 5: Basic Transcription (4-5 hours)

1. Load a test model
2. Create a small test audio file
3. POST to transcriptions endpoint
4. Verify response

## Phase 6: Streaming (4-5 hours)

1. Implement streaming endpoint
2. Test with WebSocket/SSE client
3. Verify real-time updates

## Phase 7: Full CLI Features (3-4 hours)

Implement all commands:
- `sonic run <model>`
- `sonic list`
- `sonic pack`

## Success Criteria

After Phase 5, you should be able to:
1. Build the code without errors
2. Run `./sonic serve` without crashing
3. GET `/health` and see a JSON response
4. PUT `/v1/audio/transcriptions` with an audio file

The implementation plan document covers the full roadmap, but these first 6 phases will get you a working baseline system.