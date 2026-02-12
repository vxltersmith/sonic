package inference

/*
#include "sherpa-onnx/capi/sherpa_onnx.h"
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// SherpaEngine wraps the C-API for ASR.
type SherpaEngine struct {
	recognizer *C.SherpaOnnxOnlineRecognizer
	stream     *C.SherpaOnnxOnlineStream
}

// NewSherpaEngine creates a new SherpaEngine instance.
func NewSherpaEngine() *SherpaEngine {
	return &SherpaEngine{}
}

// Init initializes the SherpaEngine with model assets.
func (e *SherpaEngine) Init(assets map[string]string, numThreads int, device string) error {
	return nil
}

// AcceptWaveform is the only thing the Bus needs to talk to.
func (e *SherpaEngine) AcceptWaveform(samples []float32) {
	if len(samples) == 0 {
		return
	}

	// Push to C-API
	C.SherpaOnnxOnlineStreamAcceptWaveform(
		e.stream,
		C.int(16000),
		(*C.float)(&samples[0]),
		C.int(len(samples)),
	)

	// Decode if GPU is ready
	for C.SherpaOnnxIsOnlineRecognizerReady(e.recognizer, e.stream) != 0 {
		C.SherpaOnnxDecodeOnlineStream(e.recognizer, e.stream)
	}
}

// Init initializes the SherpaEngine with model assets.
func (e *SherpaEngine) Init(assets map[string]string, numThreads int, device string) error {
	// Convert Go map to C array
	var cAssets **C.char
	var cValues **C.char
	count := C.int(len(assets))
	cAssets = (**C.char)(C.malloc(C.size_t(count) * C.size_t(unsafe.Sizeof(uintptr(0)))))
	cValues = (**C.char)(C.malloc(C.size_t(count) * C.size_t(unsafe.Sizeof(uintptr(0)))))

// SherpaEngine wraps the C-API for ASR.
type SherpaEngine struct {
	recognizer *C.SherpaOnnxOnlineRecognizer
	stream     *C.SherpaOnnxOnlineStream
}

// AcceptWaveform is the only thing the Bus needs to talk to.
func (e *SherpaEngine) AcceptWaveform(samples []float32) {
	if len(samples) == 0 {
		return
	}

	// Push to C-API
	C.SherpaOnnxOnlineStreamAcceptWaveform(
		e.stream,
		C.int(16000),
		(*C.float)(&samples[0]),
		C.int(len(samples)),
	)

	// Decode if GPU is ready
	for C.SherpaOnnxIsOnlineRecognizerReady(e.recognizer, e.stream) != 0 {
		C.SherpaOnnxDecodeOnlineStream(e.recognizer, e.stream)
	}
}
