package audio

import (
	"context"
)

// Resample performs linear interpolation resampling of PCM audio data
// This is a high-quality enough resampling for speech recognition use cases
func Resample(ctx context.Context, inputData, outputFormat []float32, sourceRate, targetRate int) ([]float32, error) {
	if sourceRate <= 0 || targetRate <= 0 {
		return nil, ErrInvalidSampleRate
	}
	if len(inputData) < 2 {
		return nil, ErrAudioInputEmpty
	}

	// Calculate number of output samples
	// If input format is interleaved with multiple channels, we'll assume mono
	outputSamples := int(float32(len(inputData)) * float32(targetRate) / float32(sourceRate))

	// Allocate output buffer
	outputData := make([]float32, outputSamples)

	// Linear interpolation resampling
	for i := 0; i < outputSamples; i++ {
		// Calculate position in input data
		position := (float32(i) * float32(sourceRate)) / float32(targetRate)

		// Get integer and fractional parts
		index := int(position)
		if index >= len(inputData)-1 {
			if index >= len(inputData)-1 {
				index = len(inputData) - 2
			}
		}
		fraction := position - float32(index)

		// Linear interpolation
		if index+1 < len(inputData) {
			outputData[i] = inputData[index]*(1-fraction) + inputData[index+1]*fraction
		} else {
			outputData[i] = inputData[index]
		}
	}

	return outputData, nil
}

// Downsample performs simple rate reduction
func Downsample(inputData []float32, sourceRate, targetRate int) []float32 {
	if sourceRate <= targetRate {
		return inputData
	}

	skipFactor := sourceRate / targetRate
	output := make([]float32, 0, len(inputData)/skipFactor)

	for i := 0; i < len(inputData); i += skipFactor {
		output = append(output, inputData[i])
	}

	return output
}

// Upsample performs simple rate expansion
func Upsample(inputData []float32, sourceRate, targetRate int) []float32 {
	if sourceRate >= targetRate {
		return inputData
	}

	upsampleFactor := targetRate / sourceRate
	output := make([]float32, 0, len(inputData)*upsampleFactor)

	for _, sample := range inputData {
		for i := 0; i < upsampleFactor; i++ {
			output = append(output, sample)
		}
	}

	return output
}

// UpsampleLinear performs simple linear interpolation upsampling
func UpsampleLinear(inputData []float32, sourceRate, targetRate int) []float32 {
	if sourceRate >= targetRate {
		return inputData
	}

	ratio := float32(targetRate) / float32(sourceRate)
	outputSamples := int(float32(len(inputData)) * ratio)
	output := make([]float32, outputSamples)

	for i := 0; i < outputSamples; i++ {
		position := float32(i) / ratio
		index := int(position)
		fraction := position - float32(index)

		if index < len(inputData)-1 {
			output[i] = inputData[index]*(1-fraction) + inputData[index+1]*fraction
		} else {
			output[i] = inputData[len(inputData)-1]
		}
	}

	return output
}
