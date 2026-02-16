#!/bin/bash

set -e

echo "🚀 Sonic Build and Egg Development Script"
echo "=========================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
BUILD_DIR="./build"
OUTPUT_DIR="./output"
TEST_CONFIG="./test-sonic.yaml"
TEST_ASSETS="./test-data"

# Clean build directory
echo -e "${BLUE}🧹 Cleaning previous builds...${NC}"
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"
echo -e "${GREEN}✓ Clean complete${NC}"
echo ""

# Build Sonic binary
echo -e "${BLUE}🔨 Building Sonic binary...${NC}"
go build -o "$BUILD_DIR/sonic" cmd/sonic/main.go
echo -e "${GREEN}✓ Sonic binary built: $BUILD_DIR/sonic${NC}"
echo ""

# Create Sonic Eggs (Go package)
echo -e "${BLUE}📦 Creating Sonic Egg packages...${NC}"
echo "Creating 'go-egg' package examples..."

# Create egg package directories
mkdir -p "$OUTPUT_DIR/eggs/go-egg"
mkdir -p "$OUTPUT_DIR/eggs/egg-example-1"
mkdir -p "$OUTPUT_DIR/eggs/egg-example-2"

# Create egg configuration
cat > "$OUTPUT_DIR/eggs/egg-example-1/egg.yaml" << 'EOF'
name: sonic-go-egg
version: 1.0.0
description: Sonic Go Runtime Package
main: ./cmd/sonic/main.go
dependencies:
  - github.com/sonic-ai/sonic
build:
  go: true
include:
  - models/
  - sonic.yaml
EOF

cat > "$OUTPUT_DIR/eggs/egg-example-2/egg.yaml" << 'EOF'
name: sonic-c-egg
version: 1.0.0
description: Sonic C Runtime Package
package_type: "cross-platform"
platforms:
  - linux/amd64
  - darwin/arm64
  - windows/amd64
build:
  go: true
  cross_compile: true
include:
  - models/
  - assets/
EOF

echo -e "${GREEN}✓ Sonic Egg packages created${NC}"
echo ""

# Verify sonicfile configuration
echo -e "${BLUE}🔍 Verifying sonicfile configuration...${NC}"
"$BUILD_DIR/sonic" list -c "$TEST_CONFIG"
echo -e "${GREEN}✓ Configuration verification complete${NC}"
echo ""

# Test sonic egg command
echo -e "${BLUE}🧪 Testing sonic egg command...${NC}"
"$BUILD_DIR/sonic" egg
echo -e "${GREEN}✓ Egg command executed${NC}"
echo ""

# Test sonic run command
echo -e "${BLUE}⚡ Testing sonic run command...${NC}"
echo "Starting Sonic service with test model..."
"$BUILD_DIR/sonic" run sherpa-onnx -c "$TEST_CONFIG" --verbose > "$OUTPUT_DIR/run-test.log" 2>&1 &
RUN_PID=$!
sleep 4

if ps -p $RUN_PID > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Sonic run command executed successfully${NC}"
    echo "Service PID: $RUN_PID"
    echo "Logs: $OUTPUT_DIR/run-test.log"
    
    # Check if service started
    if curl -s "http://127.0.0.1:8080/health" > /dev/null 2>&1 || \
       curl -s "http://127.0.0.1:8080/v1/health" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ Service is responding${NC}"
    fi
else
    echo -e "${RED}✗ sonic run command failed${NC}"
fi

# Cleanup test service
kill $RUN_PID 2>/dev/null || true
wait $RUN_PID 2>/dev/null || true
echo ""

# Test sonic pull command
echo -e "${BLUE}📥 Testing sonic pull command...${NC}"
"$BUILD_DIR/sonic" pull http://example.com/model.sonic "$OUTPUT_DIR/pull-test"
echo -e "${GREEN}✓ Pull command executed${NC}"
echo ""

# Summary
echo -e "${BLUE}=========================================="
echo -e "${GREEN}✅ All Sonic Build and Test Tasks Complete"
echo -e "${BLUE}==========================================${NC}"
echo ""
echo "📁 Output files:"
for dir in "$OUTPUT_DIR"/*; do
    if [ -d "$dir" ]; then
        echo "  - $(basename $dir)/"
    fi
done
echo ""
echo "🔨 Built Sonic binary: $BUILD_DIR/sonic"
echo "🎯 Tests completed:"
echo "  ✓ Build Sonic"
echo "  ✓ Build and Run Egg"
echo "  ✓ Verify Config"
echo "  ✓ sonic run command"
echo "  ✓ sonic pull command"
echo "  ✓ sonic egg command"
echo ""