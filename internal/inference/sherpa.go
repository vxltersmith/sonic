package inference

/*
#cgo LDFLAGS: -L${SRCDIR}/../../third_party/sherpa-onnx/build/lib -lsherpa-onnx-c-api
#cgo CFLAGS: -I${SRCDIR}/../../third_party/sherpa-onnx/sherpa-onnx/c-api

#include <stdlib.h>
#include "c-api.h"
*/
import "C" // <--- MUST be immediately after the comment block

import (
	"fmt"
	"unsafe"
)

type SherpaEngine struct {
	recognizer *C.SherpaOnnxOnlineRecognizer
	config     *C.SherpaOnnxOnlineRecognizerConfig
}

// Init initializes the engine using assets defined in the Sonicfile
func (e *SherpaEngine) Init(assetMap map[string]string, threads int, provider string) error {
	fmt.Printf("🚀 Initializing Sherpa-ONNX (Provider: %s, Threads: %d)\n", provider, threads)

	// 1. Setup Model Config
	// Note: You must ensure these keys exist in your sonic.yaml assets
	cTokens := C.CString(assetMap["tokens"])
	cEncoder := C.CString(assetMap["encoder"])
	cDecoder := C.CString(assetMap["decoder"])
	cJoiner := C.CString(assetMap["joiner"])
	cProvider := C.CString(provider) // "rocm", "cuda", or "cpu"
	
	defer C.free(unsafe.Pointer(cTokens))
	defer C.free(unsafe.Pointer(cEncoder))
	defer C.free(unsafe.Pointer(cDecoder))
	defer C.free(unsafe.Pointer(cJoiner))
	defer C.free(unsafe.Pointer(cProvider))

	var modelConfig C.SherpaOnnxOnlineModelConfig
	modelConfig.tokens = cTokens
	modelConfig.transducer.encoder = cEncoder
	modelConfig.transducer.decoder = cDecoder
	modelConfig.transducer.joiner = cJoiner
	modelConfig.num_threads = C.int(threads)
	modelConfig.provider = cProvider
	modelConfig.debug = C.int(1) // Enable for verbose ROCm logs

	// 2. Create Recognizer Config
	var config C.SherpaOnnxOnlineRecognizerConfig
	config.model_config = modelConfig
	config.decoding_method = C.CString("greedy_search")
	config.max_active_paths = 4

	// 3. Instantiate the Recognizer
	e.recognizer = C.SherpaOnnxCreateOnlineRecognizer(&config)
	if e.recognizer == nil {
		return fmt.Errorf("failed to create Sherpa-ONNX recognizer: check model paths and ROCm drivers")
	}

	fmt.Println("✅ Sherpa-ONNX engine ready on 7900XT")
	return nil
}

// Close cleans up C memory
func (e *SherpaEngine) Close() {
	if e.recognizer != nil {
		C.SherpaOnnxDestroyOnlineRecognizer(e.recognizer)
	}
}