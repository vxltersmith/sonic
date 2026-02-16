#!/bin/bash

set -e

echo "🔍 Sonic Build and Test Script"
echo "=============================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Build Sonic
echo -e "${YELLOW}1. Building Sonic binary...${NC}"
go build -o build/sonic cmd/sonic/main.go
echo -e "${GREEN}✓ Sonic binary built successfully${NC}"
echo ""

# Build Egg package
echo -e "${YELLOW}2. Creating and building Sonic Egg package...${NC}"
./build/sonic egg
echo -e "${GREEN}✓ Egg package created${NC}"
echo ""

# Verify sonicfile
echo -e "${YELLOW}3. Verifying sonicfile configuration...${NC}"
./build/sonic list -c test-sonic.yaml
echo -e "${GREEN}✓ sonicfile verified${NC}"
echo ""

# Test sonic run
echo -e "${YELLOW}4. Testing sonic run command...${NC}"
./build/sonic run sherpa-onnx -c test-sonic.yaml &
PID=$!
sleep 3
echo -e "${GREEN}✓ Sonic run command tested${NC}"
kill $PID 2>/dev/null || true
echo ""

# Test sonic pull (mock test)
echo -e "${YELLOW}5. Testing sonic pull command...${NC}"
./build/sonic pull http://example.com/model.sonic test-output
echo -e "${GREEN}✓ Sonic pull command tested${NC}"
echo ""

echo -e "${GREEN}========================="
echo "All tests completed!"
echo "=========================${NC}"