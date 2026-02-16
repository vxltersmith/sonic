# Sonic Egg Build and Test Scripts

This directory contains shell scripts for building, testing, and running Sonic egg packages.

## 📋 Scripts Overview

### 1. `test-sonic.sh`
**Purpose**: Basic workflow test for Sonic commands
**Use case**: Quick verification of Sonic functionality

**Features**:
- Builds Sonic binary
- Creates egg packages
- Verifies sonicfile configuration
- Tests sonic run command
- Tests sonic pull command

**Usage**:
```bash
./test-sonic.sh
```

### 2. `build-and-test-egg.sh`
**Purpose**: Comprehensive development workflow
**Use case**: For developers building Sonic components

**Features**:
- Clean build environment setup
- Sonic binary compilation
- Egg package building for Go and cross-platform
- Configuration verification
- sonic run and sonic pull command testing
- Detailed logging and output

**Usage**:
```bash
./build-and-test-egg.sh
```

### 3. `workflow-script.sh`
**Purpose**: Production-ready workflow demonstration
**Use case**: Complete Sonic development and deployment workflow

**Features**:
- Full development environment setup
- Sonic binary compilation with progress tracking
- Multiple egg package types (Go, Cross-platform)
- sonicfile configuration validation
- Active service testing with API endpoints
- sonic pull command simulation
- Clear result summary and next steps guidance

**Usage**:
```bash
./workflow-script.sh
```

## 🛠️ Sonic Egg Packages

### Go Egg Package
- **Type**: Go runtime package
- **Purpose**: Bundles Sonic Go binary with configuration and models
- **Structure**:
```
go-egg/
├── egg.yaml          # Package specification
├── sonic.yaml        # sonicfile configuration
└── models/           # Audio model files
    └── model.yaml
```

### Cross-Platform Egg Package
- **Type**: Cross-platform build
- **Purpose**: Multi-architecture Sonic deployment
- **Platforms**: linux/amd64, darwin/arm64, darwin/amd64, windows/amd64, windows/arm64

## 🎯 Sonic Commands

### sonic run
Run a Sonic deployment with specified model

```bash
sonic run <model-name> -c <config-file> [--verbose]
```

Example:
```bash
sonic run sherpa-onnx -c test-sonic.yaml --verbose
```

### sonic pull
Pull sonicfile and assets from a URL

```bash
sonic pull <url> <output-directory>
```

Example:
```bash
sonic pull http://example.com/model.sonic test-output
```

### sonic egg
Build egg packages and pack models

```bash
sonic egg
```

## 📝 Test Assets

### sonicfile: `test-sonic.yaml`
Example configuration file for testing Sonic functionality

### test-data/
Directory containing:
- `models/` - Audio model files
- `audio/` - Test audio samples

## 🚀 Quick Start

1. **Build Sonic**:
   ```bash
   go build -o build/sonic cmd/sonic/main.go
   ```

2. **Run Workflow Test**:
   ```bash
   ./workflow-script.sh
   ```

3. **Verify Commands**:
   ```bash
   ./build-and-test-egg.sh
   ```

## 📊 Output

Scripts generate output in `sonic-output/` directory:
- `build/sonic` - Compiled Sonic binary
- `sonic-output/eggs/` - Egg packages
- `sonic-output/sonic-run.log` - Service logs
- `sonic-output/pull-test/` - Pull test results

## 🔍 Testing Strategy

Each script provides:
- ✅ Build verification
- ✅ Command execution testing
- ✅ Error handling (exit codes)
- ✅ Detailed logging
- ✅ Clean environment setup

## 📘 Next Steps

After running the scripts:
1. Explore generated egg packages
2. Customize sonicfile configuration
3. Add additional test assets
4. Test with real audio models
5. Deploy to test environment

## 🛡️ Development Notes

Scripts use:
- `set -e` for error handling
- Color-coded output for better readability
- Clean environment management
- Proper process cleanup
- Detailed error reporting

## 📈 Usage Metrics

All scripts track:
- Build completion status
- Command execution time
- Process lifecycle (start/stop)
- Output file generation
- Health checks for running services