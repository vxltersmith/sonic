# AGENTS.md - Sonic Project Guidelines

## Purpose
Sonic is a lightweight, cross-platform inference engine for local speech-to-text, voice activity detection, and diarization models. This document provides coding guidelines and operational instructions for agents working on the project.

## Build, Lint, and Test Commands

```bash
# Build application
go build -o build/sonic cmd/sonic/main.go

# Run all tests
go test ./...

# Run specific test file
go test ./tests/ -v -run TestAudioProcessor

# Run specific test function
go test ./tests/ -v -run TestAudioProcessor/TestBasicTranscription

# Apply code formatting
go fmt ./...
goimports -w .

# Run static analysis
go vet ./...
```

## Code Style Guidelines

### Import Formatting
- Standard library imports: alphabetically ordered, grouped at top
- Third-party imports: alphabetically ordered
- Local package imports: grouped at end with alias if needed

### Code Formatting
Always run `go fmt ./...` and `goimports -w .` before committing.

### Naming Conventions
- **Package names**: Short, lowercase, unique (e.g., `audio`, `inference`, `server`)
- **Type names**: PascalCase (e.g., `Transcriber`, `Config`, `StreamHandler`)
- **Functions**: PascalCase for exported, camelCase for unexported
- **Constants**: UPPER_SNAKE_CASE (e.g., `DefaultSampleRate = 16000`, `MaxConcurrency = 4`)

### Error Handling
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
**Rule**: Always check errors. Never ignore them.

### Code Organization
Exported types and functions must start with capital letters. No blank imports.

### Testing Best Practices
- Write tests for all new code
- Test critical paths first
- Use descriptive test names with `t.Run()` for subtests

## CLI Interface

```bash
sonic serve [options]           # Start the API server
sonic list [options]            # List available models in sonicfile
sonic pack [options] <output>   # Package models into .sonic file
sonic status [options]          # Check Sonic daemon status
sonic version                   # Show version info
sonic help                      # Show help

Options:
  --config string   Path to sonicfile config (default: "sonic.yaml")
  --model string    Model to load from sonicfile
  --port int        Port number for server (default: 8080)
  --host string     Bind address (default: "127.0.0.1")
  --verbose / -v    Enable verbose output
  --debug           Enable debug logging
```

## Development Workflow
1. Format all code before commit
2. Write tests before fixing bugs
3. Follow Go documentation standards for exported entities
4. Ensure reliability and maintainability in infrastructure code

**Principle**: This is infrastructure code. Reliability and maintainability are paramount.