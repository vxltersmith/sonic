package inference

import (
	"context"
	"fmt"
	"time"
)

var ErrEngineNotInitialized = fmt.Errorf("engine not initialized")

// StreamingInference supports continuous online inference
type StreamingInference struct {
	engine *SherpaEngine
}

// StreamingConfig contains optional parameters for streaming inference
type StreamingConfig struct {
	ChunkSizeMs      int
	BufferSizeMs     int
	ContextSize      int // Number of previous chunks to remember
	ContinuousBuffer bool
}

// NewStreamingInference creates a new streaming inference instance
func NewStreamingInference(engine *SherpaEngine, config *StreamingConfig) *StreamingInference {
	if config == nil {
		config = &StreamingConfig{
			ChunkSizeMs:      1000,
			BufferSizeMs:     2000,
			ContextSize:      4,
			ContinuousBuffer: false,
		}
	}

	return &StreamingInference{
		engine: engine,
	}
}

// Chunk represents an audio chunk for streaming inference
type Chunk struct {
	Samples    []float32
	StartTime  time.Time
	EndTime    time.Time
	IsFinal    bool // Indicates if this is the final chunk in current utterance
}

// StreamingResult represents the result of streaming inference for a chunk
type StreamingResult struct {
	Text           string
	Tokens         []string
	Timestamps     []float64
	ChunkIndex     int
	SampleCount    int
	IsFinal        bool
}

// ProcessChunk processes a single audio chunk for streaming inference
func (si *StreamingInference) ProcessChunk(ctx context.Context, chunk *Chunk) error {
	if len(chunk.Samples) == 0 {
		return nil // Skip empty chunks
	}

	if chunk.StartTime.IsZero() {
		chunk.StartTime = time.Now()
	}

	if si.engine != nil {
		if err := si.engine.AcceptWaveform(ctx, chunk.Samples); err != nil {
			return err
		}
	}

	if chunk.IsFinal && si.engine != nil {
		return si.engine.Decode()
	}

	return nil
}

// GetIncrementalResult returns the current result for the ongoing streaming inference
func (si *StreamingInference) GetIncrementalResult(ctx context.Context, chunk *Chunk) (*StreamingResult, error) {
	if si.engine == nil {
		return nil, ErrEngineNotInitialized
	}

	text, err := si.engine.GetResult(ctx)
	if err != nil {
		return nil, err
	}

	if si.engine.sampleRate == 0 {
		si.engine.sampleRate = 16000
	}

	return &StreamingResult{
		Text:        text,
		ChunkIndex:  0,
		SampleCount: len(chunk.Samples),
		IsFinal:     false,
	}, nil
}

// EndUtterance signals the end of the current utterance to the inference engine
func (si *StreamingInference) EndUtterance(ctx context.Context) error {
	if si.engine == nil {
		return ErrEngineNotInitialized
	}

	if err := si.engine.Decode(); err != nil {
		return err
	}

	return nil
}

// Reset resets the streaming state for a new utterance
func (si *StreamingInference) Reset(ctx context.Context) error {
	if si.engine == nil {
		return ErrEngineNotInitialized
	}

	if err := si.engine.Reset(ctx); err != nil {
		return err
	}

	return nil
}

// EndOfSpeech checks if the speech has ended
func (si *StreamingInference) EndOfSpeech(ctx context.Context) bool {
	if si.engine == nil {
		return false
	}

	return si.engine.IsEndpoint()
}