# Binary Installation Guide

## Overview

Rulefy v0.2.0 introduces native Go binaries for exceptional performance (32x faster, 7.6x more memory efficient). This guide covers installation, verification, and troubleshooting for all supported platforms.

## Table of Contents

1. [Automatic Installation](#automatic-installation)
2. [Manual Installation](#manual-installation)
3. [Platform-Specific Instructions](#platform-specific-instructions)
4. [Verification](#verification)
5. [Configuration](#configuration)
6. [Troubleshooting](#troubleshooting)
7. [Switching Between Go and TypeScript](#switching-between-go-and-typescript)

---

## Automatic Installation

The Go binary is automatically downloaded during npm installation.

### Standard Installation

```bash
# Global installation (recommended)
npm install -g rulefy

# Project-local installation
npm install rulefy
```

### What Happens During Installation

1. **Platform Detection**: Detects OS (macOS, Linux, Windows) and architecture (amd64, arm64)
2. **Binary Download**: Downloads appropriate binary from GitHub Releases
3. **Installation**: Extracts to `~/.rulefy/bin/rulefy-{platform}-{arch}`
4. **Permissions**: Sets executable permissions (Unix-like systems)
5. **Verification**: Tests binary execution with `--version`

### Installation Locations

| Type | Location | Priority |
|------|----------|----------|
| Global | `~/.rulefy/bin/` | High |
| Project | `./node_modules/.bin/` | Medium |
| System | `/usr/local/bin/` | Low |

---

## Manual Installation

If automatic installation fails, follow these steps:

### Step 1: Download Binary

Visit [GitHub Releases](https://github.com/niklub/rulefy/releases) and download the appropriate binary:

| Platform | Architecture | Binary Name |
|----------|-------------|-------------|
| macOS | ARM64 (M1/M2/M3) | `rulefy-darwin-arm64` |
| macOS | AMD64 (Intel) | `rulefy-darwin-amd64` |
| Linux | ARM64 | `rulefy-linux-arm64` |
| Linux | AMD64 | `rulefy-linux-amd64` |
| Windows | AMD64 | `rulefy-windows-amd64.exe` |

### Step 2: Create Directory

```bash
# Create Rulefy binary directory
mkdir -p ~/.rulefy/bin
```

### Step 3: Move Binary

```bash
# Download and move to installation directory
# Replace {platform} and {arch} with your platform
mv ~/Downloads/rulefy-{platform}-{arch} ~/.rulefy/bin/
```

### Step 4: Make Executable (Unix-like)

```bash
chmod +x ~/.rulefy/bin/rulefy-{platform}-{arch}
```

### Step 5: Verify Installation

```bash
# Test binary directly
~/.rulefy/bin/rulefy-{platform}-{arch} --version

# Or set custom path
export RULEFY_BINARY_PATH=~/.rulefy/bin/rulefy-{platform}-{arch}
rulefy --version
```

---

## Platform-Specific Instructions

### macOS (ARM64 - M1/M2/M3)

```bash
# Download
curl -L -o rulefy-darwin-arm64 \
  https://github.com/niklub/rulefy/releases/latest/download/rulefy-darwin-arm64

# Install
mkdir -p ~/.rulefy/bin
mv rulefy-darwin-arm64 ~/.rulefy/bin/
chmod +x ~/.rulefy/bin/rulefy-darwin-arm64

# Verify
~/.rulefy/bin/rulefy-darwin-arm64 --version
```

**First Run Warning**: macOS may show "unidentified developer" warning:
1. Go to System Settings > Privacy & Security
2. Click "Allow Anyway" next to the rulefy binary message
3. Run the binary again and click "Open"

Alternatively:
```bash
xattr -d com.apple.quarantine ~/.rulefy/bin/rulefy-darwin-arm64
```

### macOS (AMD64 - Intel)

```bash
# Download
curl -L -o rulefy-darwin-amd64 \
  https://github.com/niklub/rulefy/releases/latest/download/rulefy-darwin-amd64

# Install
mkdir -p ~/.rulefy/bin
mv rulefy-darwin-amd64 ~/.rulefy/bin/
chmod +x ~/.rulefy/bin/rulefy-darwin-amd64

# Verify
~/.rulefy/bin/rulefy-darwin-amd64 --version
```

### Linux (ARM64)

```bash
# Download
wget https://github.com/niklub/rulefy/releases/latest/download/rulefy-linux-arm64

# Install
mkdir -p ~/.rulefy/bin
mv rulefy-linux-arm64 ~/.rulefy/bin/
chmod +x ~/.rulefy/bin/rulefy-linux-arm64

# Verify
~/.rulefy/bin/rulefy-linux-arm64 --version
```

### Linux (AMD64)

```bash
# Download
wget https://github.com/niklub/rulefy/releases/latest/download/rulefy-linux-amd64

# Install
mkdir -p ~/.rulefy/bin
mv rulefy-linux-amd64 ~/.rulefy/bin/
chmod +x ~/.rulefy/bin/rulefy-linux-amd64

# Verify
~/.rulefy/bin/rulefy-linux-amd64 --version
```

### Windows (AMD64)

```powershell
# Download (PowerShell)
Invoke-WebRequest -Uri https://github.com/niklub/rulefy/releases/latest/download/rulefy-windows-amd64.exe `
  -OutFile rulefy-windows-amd64.exe

# Create directory
New-Item -ItemType Directory -Force -Path $env:USERPROFILE\.rulefy\bin

# Move binary
Move-Item rulefy-windows-amd64.exe $env:USERPROFILE\.rulefy\bin\

# Verify
& "$env:USERPROFILE\.rulefy\bin\rulefy-windows-amd64.exe" --version
```

**Windows Defender**: Windows may flag the binary. Click "More info" > "Run anyway" or add to exclusions.

---

## Verification

### Check Binary Installation

```bash
# List installed binaries
ls -lh ~/.rulefy/bin/

# Expected output:
# -rwxr-xr-x  1 user  staff    11M Nov 14 12:00 rulefy-darwin-arm64
```

### Version Check

```bash
# Using npm wrapper
rulefy --version

# Direct binary execution
~/.rulefy/bin/rulefy-{platform}-{arch} --version
```

**Expected Output**:
```
Rulefy v0.2.0
Build: a20a3c9
Go: 1.21.5
Platform: darwin/arm64
```

### Performance Test

Verify you're getting Go performance:

```bash
# Should complete in ~13ms
time rulefy --help

# Compare with TypeScript fallback
RULEFY_USE_TYPESCRIPT=true time rulefy --help
```

**Go Binary**: ~0.01s (13ms)
**TypeScript**: ~0.14-0.67s (140-670ms)

---

## Configuration

### Environment Variables

Control binary detection and usage:

```bash
# Force Go binary usage
export RULEFY_USE_GO=true

# Force TypeScript fallback
export RULEFY_USE_TYPESCRIPT=true

# Custom binary path
export RULEFY_BINARY_PATH=/custom/path/to/rulefy

# Skip auto-download during installation
export RULEFY_SKIP_BINARY_DOWNLOAD=true

# Enable debug logging
export RULEFY_DEBUG=true
```

### Binary Detection Priority

Rulefy searches for binaries in this order:

1. `RULEFY_BINARY_PATH` environment variable
2. Project directory: `./bin/rulefy-{platform}-{arch}`
3. User directory: `~/.rulefy/bin/rulefy-{platform}-{arch}`
4. System directory: `/usr/local/bin/rulefy-{platform}-{arch}`
5. TypeScript fallback (if no binary found)

### Adding to PATH (Optional)

To use the binary directly without npm:

```bash
# Add to ~/.zshrc or ~/.bashrc
export PATH="$HOME/.rulefy/bin:$PATH"

# Create symlink (optional)
ln -s ~/.rulefy/bin/rulefy-{platform}-{arch} ~/.rulefy/bin/rulefy

# Now you can use:
rulefy --version
```

---

## Troubleshooting

### Issue: "Binary not found"

**Symptoms**: Rulefy falls back to TypeScript, slow performance

**Solution**:

1. Check installation:
   ```bash
   ls ~/.rulefy/bin/
   ```

2. Verify platform:
   ```bash
   uname -sm  # Should show platform and architecture
   ```

3. Manually download and install (see Manual Installation above)

4. Use debug mode:
   ```bash
   RULEFY_DEBUG=true rulefy --version
   ```

### Issue: "Permission denied"

**Symptoms**: `EACCES` error when executing binary

**Solution**:

```bash
# Fix permissions
chmod +x ~/.rulefy/bin/rulefy-*

# Verify
ls -l ~/.rulefy/bin/
```

### Issue: "Exec format error" (Linux/macOS)

**Symptoms**: Binary won't execute, wrong format

**Cause**: Wrong architecture binary downloaded

**Solution**:

1. Check your architecture:
   ```bash
   uname -m
   # arm64, aarch64 → use arm64 binary
   # x86_64, amd64 → use amd64 binary
   ```

2. Download correct binary (see Platform-Specific Instructions)

### Issue: macOS "Unidentified Developer"

**Symptoms**: macOS blocks execution

**Solutions**:

**Option 1**: Remove quarantine attribute
```bash
xattr -d com.apple.quarantine ~/.rulefy/bin/rulefy-darwin-*
```

**Option 2**: System Settings
1. System Settings > Privacy & Security
2. Scroll to Security section
3. Click "Allow Anyway" for rulefy
4. Run binary again, click "Open"

**Option 3**: Use TypeScript fallback
```bash
export RULEFY_USE_TYPESCRIPT=true
```

### Issue: Windows Defender Warning

**Symptoms**: Windows blocks or quarantines binary

**Solutions**:

**Option 1**: Add to exclusions
1. Windows Security > Virus & threat protection
2. Manage settings > Add or remove exclusions
3. Add folder: `%USERPROFILE%\.rulefy\bin`

**Option 2**: Click "More info" > "Run anyway"

**Option 3**: Use TypeScript fallback
```powershell
$env:RULEFY_USE_TYPESCRIPT="true"
```

### Issue: Slow Performance Despite Go Binary

**Symptoms**: Still seeing slow startup times

**Diagnosis**:

```bash
# Enable debug to see which implementation is used
RULEFY_DEBUG=true rulefy --version
```

**Look for**:
- `Using Go binary: /path/to/binary` ✅ Good
- `Using TypeScript fallback` ❌ Not using Go

**Solutions**:

1. Verify binary exists and is executable
2. Check environment variables aren't forcing TypeScript
3. Ensure correct platform binary is installed

### Issue: Installation Behind Corporate Proxy

**Symptoms**: npm install fails to download binary

**Solution 1**: Configure npm proxy
```bash
npm config set proxy http://proxy.company.com:8080
npm config set https-proxy http://proxy.company.com:8080
npm install -g rulefy
```

**Solution 2**: Manual installation
1. Download binary on unrestricted machine
2. Transfer to restricted machine
3. Follow Manual Installation steps

**Solution 3**: Skip binary download
```bash
RULEFY_SKIP_BINARY_DOWNLOAD=true npm install -g rulefy
# Then manually install binary
```

### Issue: Binary Crashes or Exits Unexpectedly

**Diagnosis**:

```bash
# Run with debug mode
RULEFY_DEBUG=true rulefy --version

# Check binary integrity
shasum -a 256 ~/.rulefy/bin/rulefy-*
```

**Solutions**:

1. **Re-download binary**: Corruption may have occurred
2. **Check system compatibility**: Ensure OS version supported
3. **Report issue**: Include debug output and crash logs
4. **Temporary fallback**: Use TypeScript while investigating

---

## Switching Between Go and TypeScript

### Temporarily Use TypeScript

```bash
# Single command
RULEFY_USE_TYPESCRIPT=true rulefy generate ./project

# Session-wide
export RULEFY_USE_TYPESCRIPT=true
rulefy generate ./project
```

### Temporarily Use Go Binary

```bash
# Ensure TypeScript override is not set
unset RULEFY_USE_TYPESCRIPT

# Explicitly request Go
export RULEFY_USE_GO=true
rulefy generate ./project
```

### Test Both Implementations

```bash
# Benchmark Go
time rulefy --help

# Benchmark TypeScript
time RULEFY_USE_TYPESCRIPT=true rulefy --help

# Compare results
# Go: ~13ms, TypeScript: ~140-670ms
```

### Permanent Configuration

**Option 1**: Shell profile (`.zshrc`, `.bashrc`)
```bash
# Force Go
export RULEFY_USE_GO=true

# Or force TypeScript
export RULEFY_USE_TYPESCRIPT=true
```

**Option 2**: Project `.env` file
```env
RULEFY_USE_GO=true
```

**Option 3**: npm scripts
```json
{
  "scripts": {
    "rulefy:go": "RULEFY_USE_GO=true rulefy",
    "rulefy:ts": "RULEFY_USE_TYPESCRIPT=true rulefy"
  }
}
```

---

## CI/CD Integration

### GitHub Actions

```yaml
name: Generate Rules
on: [push]

jobs:
  rulefy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - uses: actions/setup-node@v3
        with:
          node-version: '18'

      # Binary will be auto-downloaded
      - run: npm install -g rulefy

      # Verify Go binary is used
      - run: |
          RULEFY_DEBUG=true rulefy --version
          rulefy generate .
```

### GitLab CI

```yaml
generate-rules:
  image: node:18
  script:
    - npm install -g rulefy
    - rulefy generate .
  artifacts:
    paths:
      - rulefy_rules/
```

### Jenkins

```groovy
pipeline {
    agent any
    stages {
        stage('Install') {
            steps {
                sh 'npm install -g rulefy'
            }
        }
        stage('Generate') {
            steps {
                sh 'rulefy generate .'
            }
        }
    }
}
```

---

## Supported Platforms

| Platform | Architecture | Status | Notes |
|----------|-------------|--------|-------|
| macOS | ARM64 (M1/M2/M3) | ✅ Supported | Tested on macOS 13+ |
| macOS | AMD64 (Intel) | ✅ Supported | Tested on macOS 11+ |
| Linux | ARM64 | ✅ Supported | Tested on Ubuntu 20.04+ |
| Linux | AMD64 | ✅ Supported | Tested on Ubuntu 18.04+ |
| Windows | AMD64 | ✅ Supported | Tested on Windows 10+ |
| Windows | ARM64 | ❌ Not yet | Planned for future |

### Minimum System Requirements

| Component | Requirement |
|-----------|-------------|
| **RAM** | 256 MB minimum, 512 MB recommended |
| **Disk Space** | 50 MB for binary + workspace |
| **OS Version** | macOS 11+, Linux kernel 3.10+, Windows 10+ |
| **Architecture** | 64-bit (x86_64/AMD64 or ARM64) |

---

## Getting Help

### Resources

- **Documentation**: [User Guide](user-guide.md)
- **Issues**: [GitHub Issues](https://github.com/niklub/rulefy/issues)
- **Discussions**: [GitHub Discussions](https://github.com/niklub/rulefy/discussions)

### Reporting Installation Issues

When reporting installation problems, include:

1. **Platform Information**:
   ```bash
   uname -a
   node --version
   npm --version
   ```

2. **Debug Output**:
   ```bash
   RULEFY_DEBUG=true rulefy --version 2>&1 | tee debug.log
   ```

3. **Binary Information**:
   ```bash
   ls -lh ~/.rulefy/bin/
   file ~/.rulefy/bin/rulefy-*
   ```

4. **Installation Method**: npm install, manual download, etc.

---

## Summary

| Installation Method | Difficulty | Recommended For |
|-------------------|-----------|-----------------|
| **Automatic (npm install)** | Easy | Most users |
| **Manual Download** | Medium | Corporate environments, installation issues |
| **TypeScript Fallback** | Easy | Compatibility issues, unsupported platforms |

**Recommended**: Use automatic installation for best experience. The Go binary provides 32x performance improvement over TypeScript.

**Next Steps**: See [User Guide](user-guide.md) for usage instructions.
