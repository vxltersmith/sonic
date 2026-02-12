package inference
import (
	"testing"
)


func TestSimpleASR(t *testing.T) {
	engine := NewSherpaEngine()
	// Mock assets for test
	assets := map[string]string{"tokens": "../../models/tokens.txt", ...}
	engine.Init(assets, 1, "cpu") // Use CPU for local CI/CD tests

	// 1. Simulate Audio Bus push
	fakeAudio := make([]float32, 16000) // 1 second of silence/hum
	engine.AcceptWaveform(fakeAudio)

	// 2. Check result
	text := engine.GetText()
	if text == "" {
		t.Log("ASR initialized but no speech detected (expected for silence)")
	}
}