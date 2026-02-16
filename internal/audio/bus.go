package audio

import "sync"

type AudioBus struct {
	mu     sync.Mutex
	buffer []float32
	size   int
}

func NewAudioBus(capacity int) *AudioBus {
	return &AudioBus{
		buffer: make([]float32, 0, capacity),
		size:   capacity,
	}
}

func (b *AudioBus) Push(samples []float32) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buffer = append(b.buffer, samples...)
	// Simple sliding window: keep latest audio
	if len(b.buffer) > b.size {
		b.buffer = b.buffer[len(b.buffer)-b.size:]
	}
}

func (b *AudioBus) Pop() []float32 {
	b.mu.Lock()
	defer b.mu.Unlock()
	data := make([]float32, len(b.buffer))
	copy(data, b.buffer)
	b.buffer = b.buffer[:0]
	return data
}

func (b *AudioBus) Process(data []byte, sampleRate int) (*AudioData, error) {
	if len(data) == 0 {
		return nil, ErrAudioInputEmpty
	}

	return &AudioData{
		SampleRate: sampleRate,
		Channels:   1,
		BitDepth:   16,
		Data:       data,
	}, nil
}
