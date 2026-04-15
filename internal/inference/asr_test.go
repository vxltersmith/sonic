package inference

import (
	"context"
	"testing"
)

func TestSimpleASR(t *testing.T) {
	engine, err := NewSherpaEngine()
	if err != nil {
		t.Fatal(err)
	}
	config := &SherpaEngineConfig{
		NumThreads: 1,
		Provider:   "cpu",
	}
	engine.Init(config)

	// 1. Simulate Audio Bus push
	ctx := context.Background()
	fakeAudio := make([]float32, 16000) // 1 second of silence/hum
	engine.AcceptWaveform(ctx, fakeAudio)

	// 2. Check result
	text, err := engine.GetText(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if text == "" {
		t.Log("ASR initialized but no speech detected (expected for silence)")
	}
}
