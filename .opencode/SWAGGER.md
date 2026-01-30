🛰️ AsyncAPI: The Streaming Ear (sonic-asyncapi.yaml)

This is for your ws:// endpoint. It describes the bidirectional flow of binary audio in and JSON events out.
YAML

asyncapi: 3.0.0
info:
  title: Sonic Real-time Audio Stream
  version: 1.0.0
  description: Bidirectional WebSocket for low-latency STT.

channels:
  v1/audio/stream:
    address: v1/audio/stream
    messages:
      inputAudio:
        summary: Raw PCM Audio Chunks
        payload:
          type: string
          format: binary
          description: 16-bit PCM, 16kHz mono audio chunk.
      
      outputEvent:
        summary: Real-time Transcription Events
        payload:
          $ref: '#/components/schemas/SonicEvent'

components:
  schemas:
    SonicEvent:
      type: object
      required: [type, status, text]
      properties:
        type:
          type: string
          enum: [transcript, vad_boundary, error]
        status:
          type: string
          enum: [partial, final]
        text:
          type: string
          example: "Привет, как дела"
        metadata:
          type: object
          properties:
            confidence: { type: number, example: 0.98 }
            latency_ms: { type: integer, example: 42 }

👤 OpenAPI: The Shadow Whisper API (sonic-openapi.yaml)

This is the "Ollama-style" REST compatibility layer.
YAML

openapi: 3.1.0
info:
  title: Sonic Shadow API
  version: 1.0.0
  description: OpenAI-compatible Whisper endpoint.

paths:
  /v1/audio/transcriptions:
    post:
      summary: Transcribe an audio file (Stateless)
      requestBody:
        content:
          multipart/form-data:
            schema:
              type: object
              properties:
                file:
                  type: string
                  format: binary
                model:
                  type: string
                  default: "conformer-ru"
      responses:
        '200':
          description: Successful transcription
          content:
            application/json:
              example:
                text: "The final transcribed text."

🧩 The "Contract" Directory Structure

To keep your "agentic" or "human" helpers on track, organize your project like this:
Plaintext

sonic-core/
├── docs/
│   ├── openapi.yaml      # REST Contract
│   └── asyncapi.yaml    # WebSocket Contract
├── sonic.yaml           # Local Bundle Config (The manifest we built earlier)
└── README.md            # The Vision & CLI guide