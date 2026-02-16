package egg0

import (
	"testing"
)

func TestEngineCreation(t *testing.T) {
	engine := New()
	if engine == nil {
		t.Error("New() should return non-nil engine")
	}

	if engine.recognizer != nil {
		t.Error("Recognizer should not be initialized before SetConfig")
	}
}

func TestConfigValidation(t *testing.T) {
	engine := New()

	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
		},
		{
			name: "minimal config",
			config: &Config{
				SampleRate: 16000,
				FeatureDim: 80,
			},
			wantErr: false,
		},
		{
			name: "transducer with paths",
			config: &Config{
				EncoderPath: "/tmp/encoder.onnx",
				DecoderPath: "/tmp/decoder.onnx",
				JoinerPath:  "/tmp/joiner.onnx",
				TokensPath:  "/tmp/tokens.txt",
				ModelType:   "transducer",
				Provider:    "cpu",
				NumThreads:  1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := engine.loadModel(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("Engine.config() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigField(t *testing.T) {
	field := ConfigField{
		ModelType: "paraformer",
		ModelPath: "/tmp/parafomer.bin",
		Provider:  "cpu",
	}

	if field.ModelType != "paraformer" {
		t.Errorf("Expected model type paraformer, got %s", field.ModelType)
	}
}

func TestEngineLifecycle(t *testing.T) {
	engine := New()
	defer engine.Close()

	field := ConfigField{
		ModelType: "transducer",
		EncoderPath: "/tmp/encoder.onnx",
		DecoderPath: "/tmp/decoder.onnx",
		JoinerPath:  "/tmp/joiner.onnx",
		TokensPath:  "/tmp/tokens.txt",
		Provider:    "cpu",
	}

	if err := engine.AddField(field); err != nil {
		t.Fatalf("AddField failed: %v", err)
	}

	err := engine.SetConfig(&Config{
		SampleRate: 16000,
		FeatureDim: 80,
	})
	if err != nil {
		t.Fatalf("SetConfig failed: %v", err)
	}

	stream := engine.CreateStream()
	if stream == nil {
		t.Fatal("CreateStream should return a valid stream")
	}
	defer stream.Close()

	if err := stream.AcceptWaveform(16000, []float32{0.0, 0.5, -0.5}); err != nil {
		t.Fatalf("AcceptWaveform failed: %v", err)
	}

	if err := engine.Decode(stream); err != nil {
		t.Errorf("Decode failed: %v", err)
	}

	result, err := engine.GetResult(stream)
	if err != nil {
		t.Errorf("GetResult failed: %v", err)
	}
	if result == nil {
		t.Fatal("GetResult should return a valid result")
	}
}

func TestClose(t *testing.T) {
	engine := New()

	field := ConfigField{
		ModelType: "transducer",
		EncoderPath: "/tmp/encoder.onnx",
		DecoderPath: "/tmp/decoder.onnx",
		JoinerPath:  "/tmp/joiner.onnx",
		TokensPath:  "/tmp/tokens.txt",
		Provider:    "cpu",
	}

	if err := engine.AddField(field); err != nil {
		t.Fatalf("AddField failed: %v", err)
	}

	if err := engine.SetConfig(&Config{
		SampleRate: 16000,
		FeatureDim: 80,
	}); err != nil {
		t.Fatalf("SetConfig failed: %v", err)
	}

	if err := engine.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	if engine.recognizer != nil {
		t.Error("Recognizer should be nil after Close")
	}
}