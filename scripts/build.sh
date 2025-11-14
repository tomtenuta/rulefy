#!/bin/bash
# Build Rulify for all platforms

set -e

# Use the correct Go toolchain
GO=${GO:-/opt/homebrew/bin/go}

VERSION=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo "dev")}
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

LDFLAGS="-s -w \
  -X main.version=$VERSION \
  -X main.commit=$COMMIT \
  -X main.buildTime=$BUILD_TIME"

platforms=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
)

mkdir -p bin

for platform in "${platforms[@]}"; do
  IFS='/' read -r os arch <<< "$platform"
  output="bin/rulefy-${os}-${arch}"

  if [ "$os" = "windows" ]; then
    output="${output}.exe"
  fi

  echo "Building $output..."

  GOOS=$os GOARCH=$arch GOROOT= $GO build \
    -ldflags="$LDFLAGS" \
    -o "$output" \
    ./cmd/rulefy

  echo "✓ Built $output"
done

echo ""
echo "All binaries built successfully in bin/"
ls -lh bin/
