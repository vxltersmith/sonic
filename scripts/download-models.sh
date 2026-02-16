#!/bin/bash

# Simple model downloader for Sonic
# Downloads sherpa-onnx models for conformer-ru-fast

set -e

MODEL_DIR="./models"
mkdir -p "$MODEL_DIR"
mkdir -p "$MODEL_DIR/temp"
cd "$MODEL_DIR"

echo "📥 Downloading sherpa-onnx Russian conformer models..."

# Model URLs from sherpa-onnx repository
declare -A MODELS=(
    ["encoder"]="https://github.com/k2-fsa/sherpa-onnx/releases/download/v1.5/conformer-russian-v3-fast/encoder-king-large-scale-2-2020-02-01.onnx"
    ["decoder"]="https://github.com/k2-fsa/sherpa-onnx/releases/download/v1.5/conformer-russian-v3-fast/decoder-king-large-scale-2-2020-02-01.onnx"
    ["tokens"]="https://github.com/k2-fsa/sherpa-onnx/releases/download/v1.5/conformer-russian-v3-fast/tokens.txt"
    ["graph"]="https://github.com/k2-fsa/sherpa-onnx/releases/download/v1.5/conformer-russian-v3-fast/graph.bin"
    ["silence_vad"]="https://github.com/k2-fsa/sherpa-onnx/releases/download/v1.5/conformer-russian-v3-fast/silence_vad.onnx"
)

for file in "${!MODELS[@]}"; do
    url="${MODELS[$file]}"
    filename="${file}.onnx"

    if [ "$file" = "tokens" ]; then
        filename="$file.txt"
    fi

    echo "  📥 Downloading $filename..."
    wget -q "$url" -O "temp/$filename" || curl -L "$url" -o "temp/$filename"
    echo "  ✅ $filename downloaded"
done

echo ""
echo "📦 Organizing files..."

# Move files to proper structure
mv temp/*.onnx .
mv temp/*.txt .
mv temp/graph.bin .

# Remove temp directory
rm -rf temp

echo ""
echo "✅ Models are ready in $MODEL_DIR"
echo ""
echo "To package them:"
echo "  sonic pack custom-egg output/eggs/custom-egg-1"
echo ""
echo "To use with sonic serve:"
echo "  sonic serve --config sonic.yaml --model conformer-ru-fast"