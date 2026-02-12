# Sonic: High-Performance Local Audio AI Runtime

Sonic is a lightweight, cross-platform inference engine designed to bridge the gap between SOTA audio models and real-world applications.

## Installation

```bash
# Build from source
make build

# Install to system
make install

# Run help
./sonic --help
```

## Quick Start

```bash
# List available models
sonic list

# Run a streaming STT model
sonic run models/conformer-ru-fast

# Verify installation
sonic version
```

## API Compatibility

Sonic provides an OpenAI-compatible API endpoint that works as a drop-in replacement for OpenAI's Whisper API.

```bash
# Start Sonic
sonic serve --port 8080 --model models/conformer-ru-fast

# Call the API using curl
curl -X POST "http://localhost:8080/v1/audio/transcriptions" \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -F "file=@audio.wav" \
  -F "model=whisper-1"
```

## The Bundle Format

Sonic uses the `.sonic` file format to package models together:

```bash
# Package models into a bundle
sonic pack --name conformer-ru-fast \
  --config sonic.yaml \
  --assets silence_vad.onnx encoder.onnx decoder.onnx tokens.txt \
  output/conformer-ru-fast.sonf
```

See [AGENTS.md](AGENTS.md) for detailed agent guidelines.

## Building from Source

### Prerequisites
Component	Requirement	Target Platform
Go	1.21+	All (Backend & CLI)
CMake	3.22+	All (Native Extensions)
ROCm	6.0+	AMD GPU (7900XT / RDNA3)
CUDA	11.8+	NVIDIA GPU
Xcode	15.0+	Apple Silicon (CoreML/Metal)
GCC/Clang	Latest	Linux/Universal (CPU Fallback)

### Build Commands

```bash
# Build all targets
make build

# Build for current platform only
make build-local

# Build release version
make build-release

# Run tests
make test

# Run linter
make lint

# Run type checking
make typecheck
```

### Single Test Execution

```bash
# Run a specific test file
go test ./tests/...

# Run with coverage
go test -cover ./tests/...

# Run specific test function
go test -v ./tests/ -run TestTranscriber

# Run all tests with verbose output
make test-all

# Run benchmark tests
make test-bench
```

### Development Commands

```bash
# Initialize development environment
make dev-setup

# Watch files and run tests on change
make dev-watch

# Clean build artifacts
make clean
```

## Project Structure

```
sonic/
├── cmd/
│   └── sonic/           # Main CLI entry point
├── internal/
│   ├── audio/           # Audio processing and VAD
│   ├── inference/       # Inference engine (Sherpa-ONNX)
│   ├── server/          # REST API and streaming endpoints
│   └── config/          # Configuration management
├── pkg/
│   └── sonicfile/       # Sonicfile (YAML) parser
├── pkg/onnx/            # ONNX utilities
├── tests/               # Test suite
├── api/                 # OpenAI-compatible API definitions
└── docs/                # Documentation
```

## Community

- Documentation: [Wiki](https://github.com/sonic-ai/sonic/wiki)
- GitHub: [https://github.com/sonic-ai/sonic](https://github.com/sonic-ai/sonic)
- Issues: [Report a bug](https://github.com/sonic-ai/sonic/issues)

## License

MIT License - see [LICENSE](LICENSE) file for details.