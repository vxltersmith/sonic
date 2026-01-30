🔊 Sonic: High-Performance Local Audio AI Runtime

Sonic is a lightweight, cross-platform inference engine designed to bridge the gap between SOTA audio models and real-world applications. Inspired by the simplicity of Ollama and the portability of Docker, Sonic provides a standardized way to run Speech-to-Text (STT), Voice Activity Detection (VAD), and Diarization locally with zero configuration.
🚀 Key Features

    Single-Binary Simplicity: One executable to manage and run your entire audio stack.

    The "Bundle" (.sonic) Standard: Package models, VAD logic, and metadata into a single, portable artifact.

    Hardware Native: Built-in support for Apple Silicon (CoreML/MPS), NVIDIA (CUDA), and NPU acceleration via ONNX Runtime.

    OpenAI Shadow API: Drop-in replacement for OpenAI’s Whisper API for instant ecosystem compatibility.

    Streaming-First: Optimized for low-latency RNN-T and CTC architectures (e.g., Conformer).

📦 The Sonicfile (sonic.yaml)

Define your pipeline declaratively. No Python environment required.
YAML

spec_version: "1.0"
metadata:
  id: "conformer-ru-fast"
  engine: "sherpa-onnx"

pipeline:
  type: "streaming-stt"
  vad: "assets/silero_vad.onnx"
  asr:
    encoder: "assets/encoder.onnx"
    decoder: "assets/decoder.onnx"
    tokens: "assets/tokens.txt"

runtime:
  compute_units: ["gpu", "cpu"]

🛠 Project Starting Kit

Run the following script in your terminal to initialize the Sonic Core repository. It sets up a Go-based structure designed to link with Sherpa-ONNX C-bindings.
Bash

#!/bin/bash
# init_sonic.sh - Initializes the Sonic Core project structure

PROJECT_NAME="sonic-core"
mkdir -p $PROJECT_NAME/{cmd/sonic,pkg/bundle,pkg/engine,pkg/api,internal/audio}

cd $PROJECT_NAME

# Initialize Go Module
go mod init github.com/yourusername/sonic

# Create Shell Main Entry
cat <<EOF > cmd/sonic/main.go
package main

import (
	"fmt"
	"log"
	"github.com/yourusername/sonic/pkg/bundle"
)

func main() {
	fmt.Println("🔊 Sonic: High-Performance Local Audio Runtime")
	// TODO: Load bundle from CLI args
	m, err := bundle.LoadManifest("sonic.yaml")
	if err != nil {
		log.Fatalf("Failed to load bundle: %v", err)
	}
	fmt.Printf("Loaded Bundle: %s (Engine: %s)\n", m.Metadata.ID, m.Metadata.Engine)
}
EOF

# Create Manifest Parser
cat <<EOF > pkg/bundle/manifest.go
package bundle

import (
	"os"
	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Metadata struct {
		ID     string \`yaml:"id"\`
		Engine string \`yaml:"engine"\`
	} \`yaml:"metadata"\`
}

func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	err = yaml.Unmarshal(data, &m)
	return &m, err
}
EOF

# Fetch YAML dependency
go get gopkg.in/yaml.v3

echo "✅ Project '$PROJECT_NAME' initialized. Run 'go run cmd/sonic/main.go' to start."