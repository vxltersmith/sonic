package tests

import (
	"io"
	"os"
	"testing"
	"time"
)

func CreateTestAudioFile(t *testing.T, sampleCount int) (string, func()) {
	t.Helper()
	
	filename := "test_audio.raw"
	file, err := os.Create(filename)
	if err != nil {
		t.Fatalf("Failed to create test audio file: %v", err)
	}
	defer os.Remove(filename)
	defer file.Close()
	
	// Create test audio data (16000Hz, 16-bit, mono PCM)
	testData := make([]int16, sampleCount)
	for i := range testData {
		testData[i] = 1000 * int16(i%400) // Simple sine wave pattern
	}
	
	_, err = file.Write(testData)
	if err != nil {
		t.Fatalf("Failed to write test audio data: %v", err)
	}
	
	return filename, func() {}
}

func WaitForServer(url string, timeout time.Duration) bool {
	client := &http.Client{
		Timeout: 100 * time.Millisecond,
	}
	
	for i := 0; i < int(timeout/100*time.Millisecond); i++ {
		resp, err := client.Get(url)
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	return false
}
