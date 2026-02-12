# Sonic Implementation Plan

## Phase 1: Foundation & Build System
**Priority**: 🔴 Critical / 3-5 days

### Current Gaps
- Duplicate `main()` functions in cmd/sonic/main.go (line 15 and line 77)
- No Makefile for build automation
- No valid test suite structure
- Config struct undefined in cmd/sonic/main.go
- Daemon mode incomplete (internal/server/daemon.go)

### Tasks
1. **Refactor CLI Entry Point** `cmd/sonic/main.go`
   - Remove duplicate main() at line 77
   - Implement Config struct and Service constructor at line 59
   - Wire up proper CLI argument parsing for `serve`, `run`, `list`, `pack`, `status`, `start`
   - Generate valid `sonic` binary with `go build`

2. **Create Makefile**
   - Build targets: `build`, `build-local`, `test`, `lint`, `clean`
   - Dependency management (Sherpa-ONNX build)
   - Release build with optimizations

3. **Implement Daemon Mode** `internal/server/daemon.go`
   - Unix socket communication
   - Health check endpoint
   - Process management (start/stop/status)

4. **Write Test Suite** `tests/`
   - Unit tests for audio/bus.go, audio/audio.go, internal/inference/sherpa.go
   - Test all public functions with proper error handling
   - Verify CLI command routing

---

## Phase 2: Core Audio Processing
**Priority**: 🔴 Critical / 5-7 days

### Current Gaps
- AudioProcessor in audio.go returns AudioData, not implementation
- Resampel in audio.go is a placeholder (implementation missing)
- Audio bus needs connection to inference engine
- VAD (voice activity detection) not implemented

### Tasks
1. **Complete AudioProcessor** `internal/audio/audio.go`
   - Implement Process() accepting raw audio bytes
   - Normalize/trim audio before inference
   - Return proper AudioData struct with SampleRate, Channels, BitDepth
   - Add buffering for continuous streaming

2. **Implement Resampler** `internal/audio/resample.go`
   - Create new file: `internal/audio/resample.go`
   - Use high-quality resampling algorithm (libsamplerate or internal implementation)
   - Handle edge cases: zero-length, mismatched sample rates
   - Add context support for cancellation

3. **Wire Audio Bus** `internal/audio/bus.go`
   - Connect bus Push() to Processor.Process()
   - Configure proper buffer size (e.g., 2 seconds at 16000 Hz)
   - Add error channel for async error handling
   - Add shutdown mechanism

4. **Add VAD Module** `internal/audio/vad.go`
   - Create VoiceActivityDetector using Sherpa-ONNX VAD
   - Detect speech vs silence segments
   - Integrate with AudioBus (only push frames when speech detected)
   - Expose to API for streaming optimization

---

## Phase 3: Inference Engine
**Priority**: 🔴 Critical / 7-10 days

### Current Gaps
- SherpaEngine initialization incomplete (needs full ONNX loading)
- Streaming inference not implemented
- No multi-provider support (CPU/CUDA/ROCm) validation
- Text output format incorrect in main.go line 89

### Tasks
1. **Complete SherpaEngine** `internal/inference/sherpa.go`
   - Load ONNX models: silence_vad.onnx, encoder.onnx, decoder.onnx, tokens.txt
   - Setup memory pools for GPU/CUDA/ROCm providers
   - Validate model file existence on startup
   - Implement `AcceptWaveform()` to feed processed audio
   - Implement `GetText()` to return current transcript (fix formatting)

2. **Implement Streaming** `internal/inference/stream.go`
   - Support continuous online inference
   - Chunking strategy (e.g., 1-4 second audio windows)
   - Context management across chunks
   - Update transcript incrementally (not full retranscription)

3. **Add Multi-Provider Support** `internal/inference/provider.go`
   - CPU provider (fallback)
   - CUDA provider (NVIDIA)
   - ROCm provider (AMD)
   - Feature detection: detect available providers on startup
   - Priority: GPU > CPU, log if best provider unavailable

4. **Create Service Struct** `internal/inference/service.go`
   - Combine SherpaEngine with AudioProcessor
   - Manage single/global inference instance
   - Handle concurrent requests safely (mutex/chan)

---

## Phase 4: API & Server Layer
**Priority**: 🟡 High / 7-10 days

### Current Gaps
- OpenAI-compatible transcriptions endpoint incomplete
- Streaming API returns mock data (line 76 in server.go)
- PackModel implementation is stub (line 86)
- Health check endpoint needs real validation
- Config struct missing from server.go

### Tasks
1. **Complete HTTP Server** `internal/server/server.go`
   - Add Config struct and fields
   - Implement healthHandler() with real server state
   - Connect transcriptionHandler() to inference engine
   - Configure OpenAPI/Swagger docs

2. **OpenAI-Compatible API** `api/openai.go`
   - Accept multipart/form-data (file upload + model parameter)
   - Match OpenAI Whisper API spec:
     ```json
     {
       "text": "transcribed text",
       "duration": 5.2,
       "language": "en-US",
       "chunks": [...]
     }
     ```
   - Response format: `{"text": "...", "duration": 5.2, ...}`
   - Return appropriate HTTP status codes

3. **Live Streaming API** `api/stream.go`
   - Implement WebSocket or Server-Sent Events (SSE)
   - Real-time transcript updates (not mock ticker at line 74)
   - Connection close handling
   - Request cancellation context

4. **Packaging System** `pkg/packaging/pack.go`
   - ZIP models + YAML + config into .sonic file
   - Validate model integrity (checksum, file count)
   - Support password or encryption for bundles
   - Implement sonicfile parser with validation

---

## Phase 5: Configuration & I/O
**Priority**: 🟢 Medium / 3-5 days

### Current Gaps
- No runtime config management
- Model loading uses hardcoded paths
- Log level/verbosity not configurable
- CLI flags not parsed correctly

### Tasks
1. **Configuration Manager** `internal/config/config.go`
   - YAML-based config file support
   - Fields: bindings, ports, models, providers, threads, logging
   - Env var support for production settings
   - Startup validation (all required paths exist)

2. **Model Loader** `pkg/models/loader.go`
   - Load .sonic bundles at startup
   - Asset verification (checksum comparison)
   - Cache models in memory (LRU for limited models)
   - Hot-reload support for models

3. **CLI Flag Parser** `cmd/sonic/flags.go`
   - Standard flags: --port, --debug, --model, --provider
   - Subcommand parsing: `serve`, `run`, `list`, `pack`, `status`, `start`
   - Help screen generation
   - Parse errors with clear messages

4. **Logging System** `internal/logging/logger.go`
   - Structured logging (JSON for production, text for dev)
   - Log levels: debug, info, warn, error
   - Async writes to file + console
   - Log rotation for large production deployments

---

## Phase 6: Verification & Documentation
**Priority**: 🟢 Medium / Optional / 3-5 days

### Tasks
1. **Integration Tests** `tests/integration/`
   - Start Sonic server in background
   - Test API endpoints with real audio
   - Benchmark request latency
   - Test concurrent request handling

2. **End-to-End Tests**
   - Create .sonic bundle with sample models
   - Start Sonic with bundle
   - Test all CLI commands
   - Verify API compatibility with OpenAI client tooling

3. **Documentation**
   - Update README with build steps
   - Add model packaging guide
   - API reference (OpenAI-compatible endpoints)
   - Troubleshooting guide

4. **Code Review Checklist**
   - All tests passing
   - No memory leaks (go test -mem)
   - Coverage >80%
   - Performance benchmarks
   - Security audit for file paths/inputs

---

## Success Metrics

### Minimum Viable Product (MVP)
- [ ] Makefile works (build, test, lint, clean)
- [ ] CLI accepts all commands (`serve`, `run <model>`, `list`, `pack`)
- [ ] Sonic binary runs without errors
- [ ] Health check endpoint returns 200 and JSON
- [ ] Basic transcriptions working (non-streaming)

### Production Ready
- [ ] Streaming API returns real-time transcripts
- [ ] OpenAI-compatible API passes official client tests
- [ ] Multi-provider support (CPU/CUDA/ROCm all work)
- [ ] Test coverage >80%
- [ ] Memory leak free under load
- [ ] Documentation complete

### Performance Targets
- <1s cold-start startup (load all models)
- <200ms latency for single transcriptions
- Keep <5 concurrent connections without degradation