🏗️ Sonic API: Abstract Contract (v1.0)
1. The Streaming Interface (WebSocket)

This is the primary way to interact with Sonic for live applications. It follows a Bidirectional Binary/JSON protocol.
Path	ws://localhost:17000/v1/audio/stream
Input	Raw Binary (PCM 16-bit, 16kHz)
Output	JSON (Sonic Event Protocol)
State Transitions

    CONNECT: Session starts; Model is pinned to memory.

    GATE_OPEN: VAD detects speech; ASR starts processing.

    EMIT_PARTIAL: Continuous stream of "best-guess" text.

    GATE_CLOSE: Silence detected; Final transcript committed.

    DISCONNECT: Session ends; Model may unload after idle_timeout.

2. The Abstract Provider Interface (Internal Go Contract)

If you want to plug in a new engine (e.g., swapping Sherpa-ONNX for Whisper.cpp), the new engine must satisfy this Golang Interface:
Go

type AudioInferenceProvider interface {
    // Bootstrap the engine with a Sonic Bundle
    Load(bundlePath string, hardwareConfig HardwareProfile) error

    // Push raw audio bytes into the processing pipeline
    Process(chunk []byte) error

    // Pull events (Transcripts, Diarization, Heartbeats)
    Events() <-chan SonicEvent

    // Metadata about the engine's current state
    Status() ProviderStatus
}

3. The OpenAI Shadow Contract (REST)

To satisfy existing tools (Auto-code, Open WebUI), Sonic must implement the legacy Stateless API.

Request: POST /v1/audio/transcriptions

    file: (Multipart) Audio file.

    model: (String) Bundle ID (e.g., conformer-ru).

Abstract Response Object:
JSON

{
  "task_id": "snc_88219",
  "text": "The final transcribed text goes here.",
  "duration": 12.45,
  "language": "en",
  "segments": [
    { "id": 0, "start": 0.0, "end": 2.1, "text": "Hello world" }
  ]
}

🧪 Success/Failure Definitions (The "Truth" Table)
Condition	API Status Code	Event Type	Recovery Policy
VAD Silence	200 (OK)	heartbeat	Keep stream open
Unsupported Format	415	error	Close stream, suggest PCM
Hardware OOM	503	error	Unload other models, retry
Audio Clipping	200 (OK)	warning	Send "audio_saturated" flag
📂 The Contract as a Test (Gherkin Mock)

You can use this human-readable test to verify if the API is "Sonic-compliant":
Gherkin

Feature: API Abstract Compliance
  
  Scenario: Real-time Transcript Stability
    Given a raw audio stream of "The quick brown fox"
    When pushed to the Sonic Binary Stream
    Then I should receive at least 3 'partial' events
    And the final 'status: final' event must strictly match "The quick brown fox"
    And the 'latency_ms' in the metadata must be < 100ms