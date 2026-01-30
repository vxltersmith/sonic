package inference

/*
#cgo LDFLAGS: -L/usr/local/lib -lsherpa-onnx-c-api -lonnxruntime
#cgo CFLAGS: -I/usr/local/include
#include "sherpa-onnx/c-api/c-api.h"
*/
import "C"
import "fmt"

type SherpaEngine struct {
    recognizer C.SherpaOnnxOnlineRecognizer
}

func (e *SherpaEngine) Init() {
    fmt.Println("Initializing Sherpa-ONNX with ONNXRuntime backend...")
    // C-API calls happen here
}