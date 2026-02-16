// +build ignore

package main

import (
	"fmt"
	"log"

	"sonic/internal/eggs/egg0"
)

func main() {
	config := egg0.ConfigField{
		ModelType: "transducer",
		EncoderPath: "./models/encoder.onnx",
		DecoderPath: "./models/decoder.onnx",
		JoinerPath: "./models/joiner.onnx",
		TokensPath: "./models/tokens.txt",
		Provider: "cpu",
		SampleRate: 16000,
	}

	recognizer := egg0.New()
	if err := recognizer.AddField(config); err != nil {
		log.Fatalf("Failed to add config: %v", err)
	}

	if err := recognizer.SetConfig(&egg0.Config{}); err != nil {
		log.Fatalf("Failed to set config: %v", err)
	}

	stream := recognizer.CreateStream()
	defer stream.Close()

	if err := stream.AcceptWaveform(16000, []float32{0.1, -0.2, 0.3}); err != nil {
		log.Fatalf("Failed to accept waveform: %v", err)
	}

	if err := recognizer.Decode(stream); err != nil {
		log.Fatalf("Failed to decode: %v", err)
	}

	result, err := recognizer.GetResult(stream)
	if err != nil {
		log.Fatalf("Failed to get result: %v", err)
	}

	fmt.Println("Transcription:", result.Text)
	fmt.Println("Tokens:", result.Tokens)
}