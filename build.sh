#!/bin/bash

set -euo pipefail

echo "🔨 Building d2m binaries..."

# Navigate to the project root (folder containing this script)
cd "$(dirname "$0")"

# Clean any existing build artifacts
echo "🧹 Cleaning previous builds..."
rm -f d2m d2m-linux

# Set environment variables
unset GOROOT
export GOPROXY="https://proxy.golang.org,direct"

# Resolve Go binary (prefer absolute path if present)
if [ -x "/usr/local/bin/go" ]; then
  GO_BIN="/usr/local/bin/go"
else
  GO_BIN="$(command -v go)"
fi

if [ -z "${GO_BIN}" ]; then
  echo "❌ Go binary not found. Please install Go and ensure it's on your PATH."
  exit 1
fi

echo "Using Go at: ${GO_BIN}"

# Build the new binaries
echo "  📱 Building macOS binary..."
"${GO_BIN}" build -o d2m ./cmd/d2m

echo "  🐧 Building Linux binary (amd64)..."
GOOS=linux GOARCH=amd64 "${GO_BIN}" build -o d2m-linux ./cmd/d2m

# Show build info
if [ -f d2m ] && [ -f d2m-linux ]; then
  echo "✅ Both builds successful!"
  echo "📊 macOS binary size: $(du -h d2m | awk '{print $1}')"
  echo "📊 Linux binary size: $(du -h d2m-linux | awk '{print $1}')"

  echo "\nℹ️ Quick help output:"
  ./d2m -h | sed -n '1,30p'
else
  echo "❌ Build failed!"
  exit 1
fi

echo "🎉 Build complete!"
echo "💡 Run './d2m --include-metadata extended https://example.com' to test conversion"