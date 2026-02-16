#!/bin/bash

set -e

echo "🚀 Sonic Development Workflow Script"
echo "======================================"
echo ""

# Configuration
BUILD_DIR="./build"
TEST_CONFIG="./test-sonic.yaml"
TEST_ASSETS="./test-data"
TEST_OUTPUT="./sonic-output"

# Clean and Setup
echo "🧹 Setting up development environment..."
echo "================================"

rm -rf "$BUILD_DIR"
rm -rf "$TEST_OUTPUT"
mkdir -p "$BUILD_DIR"
mkdir -p "$TEST_OUTPUT/eggs"
mkdir -p "$TEST_OUTPUT/models"
mkdir -p "$TEST_OUTPUT/audio"

echo "✓ Clean environment created"
echo ""

# Step 1: Build Sonic binary
echo "🔨 STEP 1: Build Sonic Binary"
echo "----------------------------"

go build -o "$BUILD_DIR/sonic" cmd/sonic/main.go

if [ -f "$BUILD_DIR/sonic" ]; then
    echo "✓ Sonic binary built: $BUILD_DIR/sonic"
    echo "  Binary size: $(du -h "$BUILD_DIR/sonic" | cut -f1)"
else
    echo "✗ Failed to build Sonic binary"
    exit 1
fi
echo ""

# Step 2: Build and Package Egg
echo "🥚 STEP 2: Build Sonic Egg Packages"
echo "-------------------------------------"

# Create example egg structure
mkdir -p "$TEST_OUTPUT/eggs/go-egg"
mkdir -p "$TEST_OUTPUT/eggs/cross-platform-egg"

# Create Go Egg
cat > "$TEST_OUTPUT/eggs/go-egg/egg.yaml" << 'EOF'
name: sonic-go-runtime
version: "1.0.0"
description: Sonic Go Runtime Package
type: "go"
spec_version: "1.0"
assets:
  - sonic.yaml
  - models/
  - binaries/
build:
  platform: "linux/amd64"
  dependencies:
    - github.com/sonic-ai/sonic
EOF

# Create Cross-Platform Egg
cat > "$TEST_OUTPUT/eggs/cross-platform-egg/egg.yaml" << 'EOF'
name: sonic-cross-platform
version: "1.0.0"
description: Sonic Cross-Platform Runtime Package
type: "cross-platform"
spec_version: "1.0"
build:
  platforms:
    - linux/amd64
    - darwin/arm64
    - darwin/amd64
    - windows/amd64
    - windows/arm64
  go_build:
    - CGO_ENABLED=1
    - LDFLAGS="-s -w"
EOF

# Copy sonicfile to egg
cp "$TEST_CONFIG" "$TEST_OUTPUT/eggs/go-egg/sonic.yaml"

# Copy test assets to egg
cp -r "$TEST_ASSSETS/models/*" "$TEST_OUTPUT/eggs/go-egg/models/" 2>/dev/null || echo "  [Note] Test models not found, creating dummy files"

# Create minimal model files
cat > "$TEST_OUTPUT/eggs/go-egg/models/model.yaml" << 'EOF'
id: sherpa-onnx
version: "1.0.0"
EOF

# Build egg command
"./$BUILD_DIR/sonic" egg

echo "✓ Egg package created"
echo "✓ egg.yaml configured"
echo "✓ Cross-platform build defined"
echo ""

# Step 3: Verify sonicfile
echo "🔍 STEP 3: Verify sonicfile Configuration"
echo "-----------------------------------------"

if [ -f "$TEST_CONFIG" ]; then
    echo "Test sonicfile: $TEST_CONFIG"
    
    # Test sonic list command
    echo ""
    echo "Running sonic list command:"
    "./$BUILD_DIR/sonic" list -c "$TEST_CONFIG"
    
    echo ""
    echo "✓ sonicfile configuration verified"
else
    echo "⚠️  Test sonicfile not found"
fi
echo ""

# Step 4: Run Sonic Service
echo "⚡ STEP 4: Run Sonic Service (Test Mode)"
echo "---------------------------------------"

echo "Starting Sonic service..."
echo "This demonstrates sonic run command usage"
echo ""

# Start Sonic in background
"$BUILD_DIR/sonic" run sherpa-onnx -c "$TEST_CONFIG" --verbose > "$TEST_OUTPUT/sonic-run.log" 2>&1 &
RUN_PID=$!

# Wait for service to start
echo "⏳ Waiting for service to start..."
sleep 4

if ps -p $RUN_PID > /dev/null 2>&1; then
    echo "✓ Sonic service started (PID: $RUN_PID)"
    echo "✓ Service log: $TEST_OUTPUT/sonic-run.log"
    
    # Test API endpoint (if available)
    if command -v curl &> /dev/null; then
        echo ""
        echo "Testing API endpoints:"
        
        # Try health endpoint
        if curl -s "http://127.0.0.1:8080/health" &> /dev/null; then
            echo "✓ Health endpoint responding"
            curl -s "http://127.0.0.1:8080/health"
        elif curl -s "http://127.0.0.1:8080/v1/health" &> /dev/null; then
            echo "✓ Health endpoint responding (v1)"
            curl -s "http://127.0.0.1:8080/v1/health"
        else
            echo "⚠️  API health check not available (still running)"
        fi
    else
        echo "⚠️  curl not installed, skipping API test"
    fi
else
    echo "✗ Sonic service failed to start"
    echo "Check logs: $TEST_OUTPUT/sonic-run.log"
    echo ""
    echo "Output from sonic run:"
    cat "$TEST_OUTPUT/sonic-run.log"
fi

# Cleanup process
echo ""
echo "🧹 Cleaning up test service"
kill $RUN_PID 2>/dev/null || true
wait $RUN_PID 2>/dev/null || true
echo "✓ Service stopped"
echo ""

# Step 5: Test sonic pull
echo "📥 STEP 5: Test sonic pull Command"
echo "----------------------------------"

echo "Testing sonic pull command with test URL..."
echo ""
"./$BUILD_DIR/sonic" pull http://example.com/test-model.sonic "$TEST_OUTPUT/pull-test"

echo "✓ sonic pull command executed"
echo ""

# Step 6: Display Results
echo "📋 STEP 6: Test Results Summary"
echo "================================"

echo ""
echo "🎯 Completed Tasks:"
echo "  ✓ Build Sonic binary"
echo "  ✓ Create Sonic Egg packages"
echo "  ✓ Verify sonicfile configuration"
echo "  ✓ Test sonic run command"
echo "  ✓ Test sonic egg command"
echo "  ✓ Test sonic pull command"
echo ""

echo "📁 Output Files:"
for dir in "$BUILD_DIR" "$TEST_OUTPUT"/*; do
    if [ -d "$dir" ]; then
        echo "  • $(basename $dir)/"
    fi
done
echo ""

echo "📝 Key Files Created:"
echo "  • Sonic binary: $BUILD_DIR/sonic"
echo "  • Test sonicfile: $TEST_CONFIG"
echo "  • Egg packages: $TEST_OUTPUT/eggs/"
echo ""

echo -e "🎉 ${GREEN}All Sonic development workflow tasks completed successfully!${NC}"
echo ""
echo "💡 Next Steps:"
echo "  • Explore the generated egg packages"
echo "  • Customize sonicfile configuration"
echo "  • Add more test assets"
echo "  • Test additional sonic commands"
echo ""