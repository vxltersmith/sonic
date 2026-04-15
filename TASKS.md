Understood. I will discard the outdated markdown content and focus on the architecture we've discussed: The Sonic Daemon as a high-performance, zero-dependency "Ollama for Audio," featuring WASM-powered "Eggs" and native Go/Sherpa integration.

Here is a fresh, "Rock Solid" Implementation_plan.md that reflects our current vision.
Implementation Plan: Sonic (The Audio Daemon)
🎯 Vision

To build a standalone, hardware-accelerated ASR/TTS daemon that mimics the Ollama UX. It uses a Static Go core, Sherpa-ONNX for inference (ROCm/CUDA/CPU), and Sonic-Eggs (WASM + Weights) for modular, programmable model distribution.
Phase 1: The "Sonic-Egg" & WASM Runtime

Goal: Create a programmable model format that decouples weights from logic.

    [ ] Egg Specification: Define the .egg bundle (Zstd-compressed) containing:

        model.onnx / weights.bin

        manifest.json (Metadata & Hardware requirements)

        plugin.wasm (Custom pre-processing/post-processing logic)

    [ ] WASM Host (wazero): Integrate a zero-dependency WASM runtime into the Go core.

    [ ] Logic Offloading: Implement a "Hook" system where the Egg's WASM can handle phonetic transliteration (like your SLERP-mapping) or VAD logic without changing the Go binary.

Phase 2: Static Hardware Core

Goal: Solve the "Dependency Hell" by building a single, portable binary.

    [ ] CGO Static Linkage: Finalize the build pipeline to statically link libonnxruntime and libsherpa-onnx for Linux (AMD/Nvidia).

    [ ] Execution Provider (EP) Discovery: Implement a runtime "Handshake" to detect ROCm (7900XT) or CUDA and load the corresponding optimized graph.

    [ ] Memory Staging: Implement a shared memory pool to prevent PCIe bottlenecks between the Go Audio Bus and the GPU VRAM.

Phase 3: The Multi-Tenant Audio Bus

Goal: Manage concurrent streams and "Solo-Mode" low-latency paths.

    [ ] The "Sonic Bus": A Go-native streaming buffer using channels for zero-copy audio passing.

    [ ] Solo-Inference Optimization: A dedicated path for local system microphone capture with <100ms latency.

    [ ] Virtual Device Sink: (Future) A loopback driver to capture system audio directly into the Bus.

Phase 4: Unified Daemon & API Layer

Goal: Standardize communication via Sockets and OpenAI-compatible APIs.

    [ ] Unix Domain Socket (UDS): Implement the primary local "Control Channel" using JSON-RPC.

    [ ] OpenAI-Compatible Engine: Implement /v1/audio/transcriptions (Batch) and a custom WebSocket /v1/audio/realtime (Streaming).

    [ ] Automatic Daemon Lifecycle: Ensure the sonic CLI can trigger a background daemon start if one isn't running (the Ollama "magic").

Phase 5: Developer Experience (CLI)

    [ ] sonic run <egg>: Pull, load, and open a transcription session in one command.

    [ ] sonic pack: A developer tool to convert raw ONNX and Go-compiled WASM into a .egg.

    [ ] sonic top: A dashboard to monitor VRAM usage on the 7900XT and active audio streams.

🚀 Immediate Next Steps

    The WASM Prototype: Setup a simple wazero instance in Go that takes a []float32 and returns a modified []float32 (Normalization hook).

    The 7900XT Makefile: Create a Docker-based build environment that produces a Linux binary with statically linked ROCm libraries.

    Packaging Logic: Define the pkg/egg package in Go to read/write the new bundle format.