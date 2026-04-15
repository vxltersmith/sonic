package egg0

import (
	"fmt"
	"os"
	"strings"

	sherpa "github.com/k2-fsa/sherpa-onnx-go/sherpa_onnx"
)

type AudioData struct {
	SampleRate    int
	Channels      int
	BitsPerSample int
	Data          []float32
}

type RecognitionResult struct {
	Text       string
	Tokens     []string
	Timestamps []float32
	Duration   float32
}

type Config struct {
	SampleRate     int
	FeatureDim     int
	EncoderPath    string
	DecoderPath    string
	SilenceVad     string
	JoinerPath     string
	TokensPath     string
	ModelPath      string
	ModelType      string
	Provider       string
	NumThreads     int
	Debug          bool
	Language       string
	TranscriptTask string
	TailPaddings   int
	LMModel        *string
	LMScale        float32
}

var DefaultConfig = &Config{
	SampleRate:   16000,
	FeatureDim:   80,
	ModelType:    "transducer",
	Provider:     "cpu",
	NumThreads:   1,
	TailPaddings: 0,
}

type ConfigField struct {
	EncoderPath    string
	DecoderPath    string
	JoinerPath     string
	ModelPath      string
	TokensPath     string
	ModelType      string
	Provider       string
	LMModel        *string
	LMScale        float32
	SampleRate     int
	FeatureDim     int
	TranscriptTask string
	Language       string
	TailPaddings   int
}

type Engine struct {
	recognizer                                                  *sherpa.OfflineRecognizer
	encoderPath, decoderPath, joinerPath, modelPath, tokensPath string
	modelType, provider                                         string
	lmModel                                                     *string
	lmScale                                                     float32
	sampleRate                                                  int
	featureDim                                                  int
	transcriptTask                                              string
	language                                                    string
	tailPaddings                                                int
}

func New() *Engine {
	return &Engine{}
}

func (e *Engine) SetConfig(config *Config) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	if config.ModelType == "" {
		config.ModelType = "transducer"
	}
	if config.Provider == "" {
		config.Provider = "cpu"
	}
	if config.NumThreads == 0 {
		config.NumThreads = 1
	}
	if config.SampleRate == 0 {
		config.SampleRate = 16000
	}
	if config.FeatureDim == 0 {
		config.FeatureDim = 80
	}

	fmt.Printf("Preparing AI model configuration\n")

	cfg := sherpa.OfflineRecognizerConfig{}

	cfg.FeatConfig.SampleRate = config.SampleRate
	cfg.FeatConfig.FeatureDim = config.FeatureDim
	cfg.ModelConfig.ModelType = config.ModelType
	cfg.ModelConfig.Provider = config.Provider
	cfg.ModelConfig.NumThreads = config.NumThreads

	switch config.ModelType {
	case "transducer":
		fmt.Printf("Setting up Transducer model\n")
		fmt.Printf("  Encoder:   %s\n", config.EncoderPath)
		fmt.Printf("  Decoder:   %s\n", config.DecoderPath)
		fmt.Printf("  Joiner:    %s\n", config.JoinerPath)

		cfg.ModelConfig.Transducer.Encoder = config.EncoderPath
		cfg.ModelConfig.Transducer.Decoder = config.DecoderPath
		cfg.ModelConfig.Transducer.Joiner = config.JoinerPath
	case "paraformer":
		fmt.Printf("Setting up Paraformer model\n")
		fmt.Printf("  Model:     %s\n", config.ModelPath)
		cfg.ModelConfig.Paraformer.Model = config.ModelPath
	case "whisper":
		fmt.Printf("Setting up Whisper model %s\n", config.ModelPath)
		cfg.ModelConfig.Whisper.Encoder = config.EncoderPath
		cfg.ModelConfig.Whisper.Decoder = config.DecoderPath
		cfg.ModelConfig.Whisper.Language = config.Language
		cfg.ModelConfig.Whisper.Task = config.TranscriptTask
		cfg.ModelConfig.Whisper.TailPaddings = config.TailPaddings
	case "zipformer-ctc":
		fmt.Printf("Setting up Zipformer CTC model\n")
		fmt.Printf("  Model:     %s\n", config.ModelPath)
		cfg.ModelConfig.ZipformerCtc.Model = config.ModelPath
	case "nemo-ctc":
		fmt.Printf("Setting up NeMo CTC model\n")
		fmt.Printf("  Model:     %s\n", config.ModelPath)
		cfg.ModelConfig.NemoCTC.Model = config.ModelPath
	default:
		fmt.Printf("Using default model type: %s\n", config.ModelType)
	}

	if config.TokensPath != "" {
		cfg.ModelConfig.Tokens = config.TokensPath
	}

	if config.LMModel != nil {
		cfg.LmConfig.Model = *config.LMModel
		cfg.LmConfig.Scale = config.LMScale
	}

	fmt.Printf("Provider: %s, Threads: %d\n", config.Provider, config.NumThreads)
	fmt.Printf("Sample rate: %d, Feature dim: %d\n", config.SampleRate, config.FeatureDim)

	return e.loadModel(&cfg)
}

func (c *Config) DecodePath() string {
	return c.DecoderPath
}

func (c *Config) Validate(config interface{}) error {
	if c.SampleRate == 0 {
		c.SampleRate = DefaultConfig.SampleRate
	}
	if c.FeatureDim == 0 {
		c.FeatureDim = DefaultConfig.FeatureDim
	}
	if c.ModelType == "" {
		c.ModelType = DefaultConfig.ModelType
	}
	if c.Provider == "" {
		c.Provider = DefaultConfig.Provider
	}
	if c.NumThreads == 0 {
		c.NumThreads = DefaultConfig.NumThreads
	}

	return nil
}

func (c *Config) InitDefaults() {
	*c = *DefaultConfig
}

func (e *Engine) AddField(field *ConfigField) error {
	if field.EncoderPath != "" {
		e.encoderPath = field.EncoderPath
	}
	if field.DecoderPath != "" {
		e.decoderPath = field.DecoderPath
	}
	if field.JoinerPath != "" {
		e.joinerPath = field.JoinerPath
	}
	if field.ModelPath != "" {
		e.modelPath = field.ModelPath
	}
	if field.TokensPath != "" {
		e.tokensPath = field.TokensPath
	}
	if field.ModelType != "" {
		e.modelType = field.ModelType
	}
	if field.Provider != "" {
		e.provider = field.Provider
	}
	if field.LMModel != nil {
		e.lmModel = field.LMModel
	}
	if field.LMScale != 0 {
		e.lmScale = field.LMScale
	}
	if field.SampleRate != 0 {
		e.sampleRate = field.SampleRate
	}
	if field.FeatureDim != 0 {
		e.featureDim = field.FeatureDim
	}
	if field.TranscriptTask != "" {
		e.transcriptTask = field.TranscriptTask
	}
	if field.Language != "" {
		e.language = field.Language
	}
	if field.TailPaddings != 0 {
		e.tailPaddings = field.TailPaddings
	}
	return nil
}

func (e *Engine) loadModel(cfg *sherpa.OfflineRecognizerConfig) error {
	fmt.Println("Loading AI model...")
	if err := os.MkdirAll("assets", 0755); err != nil {
		return fmt.Errorf("failed to create assets directory: %w", err)
	}
	recognizer := sherpa.NewOfflineRecognizer(cfg)
	if recognizer == nil {
		return fmt.Errorf("failed to create recognizer")
	}
	e.recognizer = recognizer
	fmt.Println("✅ Model loaded successfully")
	return nil
}

type streamHolder struct {
	stream *sherpa.OfflineStream
}

func (e *Engine) CreateStream() *streamHolder {
	stream := sherpa.NewOfflineStream(e.recognizer)
	if stream == nil {
		return nil
	}
	return &streamHolder{stream: stream}
}

func (s *streamHolder) AcceptWaveform(sampleRate int, samples []float32) error {
	if s.stream == nil {
		return fmt.Errorf("stream not created")
	}
	s.stream.AcceptWaveform(sampleRate, samples)
	return nil
}

func (s *streamHolder) Close() error {
	sherpa.DeleteOfflineStream(s.stream)
	return nil
}

func (e *Engine) Decode(stream *streamHolder) error {
	if e.recognizer == nil || stream == nil {
		return fmt.Errorf("engine or stream not initialized")
	}
	e.recognizer.Decode(stream.stream)
	return nil
}

func (e *Engine) GetResult(stream *streamHolder) (*RecognitionResult, error) {
	if e.recognizer == nil || stream == nil {
		return nil, fmt.Errorf("engine or stream not initialized")
	}
	result := stream.stream.GetResult()
	return &RecognitionResult{
		Text:       strings.ToLower(result.Text),
		Tokens:     result.Tokens,
		Timestamps: result.Timestamps,
		Duration:   float32(len(result.Timestamps)) / float32(result.Timestamps[0]),
	}, nil
}

func (e *Engine) IsEndpoint() bool {
	return false
}

func (e *Engine) Close() error {
	if e.recognizer != nil {
		sherpa.DeleteOfflineRecognizer(e.recognizer)
		e.recognizer = nil
	}
	return nil
}

var ErrEngineNotInitialized = fmt.Errorf("engine not initialized")

func NewConfig() *Config {
	return &Config{
		SampleRate:   DefaultConfig.SampleRate,
		FeatureDim:   DefaultConfig.FeatureDim,
		ModelType:    DefaultConfig.ModelType,
		Provider:     DefaultConfig.Provider,
		NumThreads:   DefaultConfig.NumThreads,
		TailPaddings: DefaultConfig.TailPaddings,
	}
}

func DecodePath(path string) {
}

func SilenceVad(path string) {
}

var (
	encoderPath, decoderPath, joinerPath, modelPath, tokensPath string
	modelType, provider                                         string
	lmModel                                                     *string
	lmScale                                                     float32
	sampleRate                                                  int
	featureDim                                                  int
	transcriptTask                                              string
	language                                                    string
	tailPaddings                                                int
)
