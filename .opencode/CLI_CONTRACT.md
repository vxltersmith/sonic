To move from "philosophy" to a "contract," we need a Human-Readable Behavioral Specification. This is a document that acts as both a user manual and a test suite.

Think of this as Sonic's Interface Contract. It defines how the CLI behaves, how the config is parsed, and what the user should expect as a "success" state.
🛠 Sonic CLI: Behavioral Contract (v1.0)

This contract uses a Given-When-Then structure (Gherkin style), which is the industry standard for human-readable technical requirements.
1. Model Lifecycle (sonic run)

Description: The core command to pull, load, and serve a bundle.

    Scenario: Starting a streaming session

        Given: I have a bundle named conformer-ru-live.

        When: I run sonic run conformer-ru-live.

        Then: Sonic should validate the sonic.yaml checksum.

        And: It should output: [OK] Engine: Sherpa-ONNX | Device: MPS (Metal) | Port: 17000.

        And: A WebSocket at ws://localhost:17000/v1/audio/stream should be ready for binary input.

2. Manifest Validation (sonic lint)

Description: Ensures a .sonic bundle or sonic.yaml is technically sound before execution.

    Scenario: Detecting missing assets

        Given: A sonic.yaml that references encoder.onnx, but the file is missing from the /assets folder.

        When: I run sonic lint ..

        Then: The process should exit with code 1.

        And: The output should state: [ERROR] Asset Missing: 'assets/encoder.onnx' required by component 'asr'.

3. Hardware Benchmarking (sonic test)

Description: A command to verify the Real-Time Factor (RTF) on the local machine.

    Scenario: Performance Check

        When: I run sonic test conformer-ru-live --bench 30s.

        Then: Sonic should run a synthetic 30-second audio buffer through the pipeline.

        And: Output a table: | Component | Latency (P95) | Throughput (RTF) | Memory | | :--- | :--- | :--- | :--- | | VAD | 2ms | 0.001x | 45MB | | ASR | 45ms | 0.12x | 850MB |

📄 The Descriptive Contract: SONIC.md

In the spirit of CLAUDE.md or OLLAMA's Modelfile, this is the file that stays in your repo to define the project's "Ground Truth" for any agent or developer.
Markdown

# 🤝 The Sonic Interface Contract

### CLI Command Set
- `sonic run <id>`      : Load bundle, start VAD/ASR loop and HTTP/WS server.
- `sonic pull <id>`     : Download a pre-built bundle from the Sonic Hub.
- `sonic list`          : Show local bundles and their hardware affinity.
- `sonic stop <id>`     : Unload a model from VRAM/RAM immediately.
- `sonic serve`         : Headless mode (daemon) for system integration.

### The "Zero-Surprise" Rules
1. **Idempotency:** Running `sonic pull` on an existing model only checks for updates.
2. **Audio Standard:** All input via CLI/Pipe must be 16kHz Mono PCM unless specified.
3. **Exit Codes:** - `0`: Success.
   - `1`: Manifest/Configuration Error.
   - `2`: Hardware/Inference Error (e.g., CUDA out of memory).

### Bundle Layout Contract
A valid `.sonic` archive MUST contain:
- `/sonic.yaml`      (The Brain)
- `/assets/*.onnx`   (The Muscle)
- `/vocab/tokens.txt` (The Language)

🧪 Integration Test (Bash Prototype)

You can literally use this script to test if your Go binary satisfies the contract.
Bash

#!/bin/bash
# test_contract.sh

echo "Testing Sonic CLI Contract..."

# Test 1: Version check
if ./sonic --version | grep -q "1.0"; then
    echo "✅ [PASS] Version reporting"
else
    echo "❌ [FAIL] Version reporting"
fi

# Test 2: Error on invalid manifest
if ./sonic lint ./invalid_dir 2>&1 | grep -q "ERROR"; then
    echo "✅ [PASS] Graceful error handling"
else
    echo "❌ [FAIL] Should have failed on invalid manifest"
fi