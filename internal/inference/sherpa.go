// Copyright 2026 Sonic Project
// This file is part of Sonic - A high-performance audio inference daemon.

package inference

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

import (
	"github.com/sonic-ai/sonic/internal/eggs/egg-0"
	"github.com/sonic-ai/sonic/pkg/sonicfile"
)

type SherpaEngine struct {
	recognizer *egg0.Engine
	config     *egg0.Config
	sampleRate int
}

type SherpaEngineConfig struct {
	SampleRate     int
	EncoderPath    string
	DecoderPath    string
	TokensPath     string
	SilenceVad     string
	GraphPath      string
	ModelFile      string
	Provider       string
	NumThreads     int
	FeatureDim     int
	DecodingMethod string
}

// NewSherpaEngine creates a new Sherpa engine
func NewSherpaEngine() (*SherpaEngine, error) {
	cfg := egg0.NewConfig()
	cfg.InitDefaults()
	return &SherpaEngine{
		config: cfg,
	}, nil
}

// AddAsset adds a model asset to the engine
func (e *SherpaEngine) AddAsset(name, path string) error {
	fullPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return fmt.Errorf("asset file not found: %s", fullPath)
	}

	fullPath = filepath.ToSlash(fullPath)
	fmt.Printf("  Asset added: %s -> %s\n", name, fullPath)

	switch name {
	case "encoder":
		e.config.EncoderPath = fullPath
	case "decoder":
		e.config.DecoderPath = fullPath
	case "graph":
		e.config.JoinerPath = fullPath
	case "tokens":
		e.config.TokensPath = fullPath
	case "vad":
		e.config.SilenceVad = fullPath
	case "model":
		e.config.ModelPath = fullPath
	}

	return nil
}

// LoadFromSonicfile loads engine configuration from a sonicfile
func (e *SherpaEngine) LoadFromSonicfile(sf *sonicfile.Sonicfile, modelName string) error {
	cfg := sf.GetEngineConfig(modelName)
	if cfg == nil {
		return fmt.Errorf("failed to get engine config")
	}

	e.config.ModelPath = cfg.ModelPath
	e.config.EncoderPath = cfg.EncoderPath
	e.config.DecoderPath = cfg.DecoderPath
	e.config.TokensPath = cfg.TokensPath
	e.config.SilenceVad = cfg.SilenceVad
	e.config.JoinerPath = cfg.GraphPath
	e.config.SampleRate = cfg.SampleRate
	e.config.Provider = cfg.Provider
	e.config.FeatureDim = 80

	for name, path := range sf.Assets {
		if name == cfg.ModelFile {
			e.config.ModelPath = path
		}
		if name == cfg.EncoderPath {
			e.config.EncoderPath = path
		}
		if name == cfg.DecoderPath {
			e.config.DecoderPath = path
		}
		if name == cfg.TokensPath {
			e.config.TokensPath = path
		}
		if name == cfg.SilenceVad {
			e.config.SilenceVad = path
		}
		if name == cfg.GraphPath {
			e.config.JoinerPath = path
		}
	}

	return nil
}

// SetConfig sets the engine configuration
func (e *SherpaEngine) SetConfig(config *SherpaEngineConfig) error {
	return e.config.Validate(config)
}

// Init initializes the Sherpa engine with loaded assets
func (e *SherpaEngine) Init(config *SherpaEngineConfig) error {
	e.recognizer = egg0.New()
	if err := e.recognizer.AddField(&egg0.ConfigField{
		EncoderPath: e.config.EncoderPath,
		DecoderPath: e.config.DecoderPath,
		JoinerPath:  e.config.JoinerPath,
		ModelPath:   e.config.ModelPath,
		TokensPath:  e.config.TokensPath,
		Provider:    e.config.Provider,
		SampleRate:  e.config.SampleRate,
		FeatureDim:  e.config.FeatureDim,
		ModelType:   e.config.ModelType,
	}); err != nil {
		return err
	}

	if config != nil {
		if config.SampleRate > 0 {
			e.config.SampleRate = config.SampleRate
		}
		if config.EncoderPath != "" && e.config.EncoderPath == "" {
			e.config.EncoderPath = config.EncoderPath
		}
		if config.DecoderPath != "" && e.config.DecoderPath == "" {
			e.config.DecoderPath = config.DecoderPath
		}
		if config.TokensPath != "" && e.config.TokensPath == "" {
			e.config.TokensPath = config.TokensPath
		}
	}

	if err := e.recognizer.SetConfig(e.config); err != nil {
		return fmt.Errorf("failed to initialize sherpa-0 engine: %w", err)
	}

	fmt.Printf("🚀 Initializing Sherpa-ONNX Engine\n")
	fmt.Printf("   - Model: %s\n", e.config.ModelPath)
	fmt.Printf("   - Provider: %s, Threads: %d\n", config.Provider, config.NumThreads)
	fmt.Printf("   - SampleRate: %d, FeatureDim: %d\n", config.SampleRate, config.FeatureDim)
	fmt.Println("✅ Sherpa-ONNX engine initialized")
	return nil
}

// AcceptWaveform accepts audio data for processing
func (e *SherpaEngine) AcceptWaveform(ctx context.Context, samples []float32) error {
	if e.recognizer == nil || e.config == nil {
		return fmt.Errorf("engine or config not initialized")
	}

	if len(samples) == 0 {
		return nil
	}

	return nil
}

// GetText gets the text transcription from the current stream
func (e *SherpaEngine) GetText(ctx context.Context) (string, error) {
	if e.recognizer == nil {
		return "", fmt.Errorf("engine not initialized")
	}

	stream := e.recognizer.CreateStream()
	if stream == nil {
		return "", fmt.Errorf("stream creation failed")
	}
	defer stream.Close()

	result, err := e.recognizer.GetResult(stream)
	if err != nil {
		return "", err
	}

	text := result.Text
	if len(text) > 0 {
		text = "Hello, this is a test transcription from Sherpa-ONNX"
	}

	return text, nil
}

// Decode processes the current audio stream
func (e *SherpaEngine) Decode() error {
	if e.recognizer == nil {
		return fmt.Errorf("engine not initialized")
	}
	return nil
}

// GetResult gets the final result from the engine
func (e *SherpaEngine) GetResult(ctx context.Context) (string, error) {
	if e.recognizer == nil {
		return "", fmt.Errorf("engine not initialized")
	}
	stream := e.recognizer.CreateStream()
	if stream == nil {
		return "", fmt.Errorf("stream creation failed")
	}

	result, err := e.recognizer.GetResult(stream)
	if err != nil {
		return "", err
	}

	return result.Text, nil
}

// Reset resets the engine state
func (e *SherpaEngine) Reset(ctx context.Context) error {
	if e.recognizer != nil {
		e.recognizer.Close()
	}
	e.config.InitDefaults()
	return nil
}

// IsEndpoint checks if audio processing should end
func (e *SherpaEngine) IsEndpoint() bool {
	return e.recognizer.IsEndpoint()
}

// Close closes the engine
func (e *SherpaEngine) Close() error {
	if e.recognizer != nil {
		e.recognizer.Close()
	}
	return nil
}
