module github.com/sonic-ai/sonic

go 1.22.0

require (
	github.com/k2-fsa/sherpa-onnx-go v1.12.24
	github.com/spf13/cobra v1.10.2
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/k2-fsa/sherpa-onnx-go-linux v1.12.24 // indirect
	github.com/k2-fsa/sherpa-onnx-go-macos v1.12.24 // indirect
	github.com/k2-fsa/sherpa-onnx-go-windows v1.12.24 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
)

replace github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx => ./third_party/sherpa-onnx
