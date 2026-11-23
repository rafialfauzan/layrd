#!/bin/bash

# Build script untuk Layrd dengan version injection
# Jalankan di Git Bash atau WSL: ./build.sh

set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

echo "Building frontend..."
npm --prefix frontend run build

# Pastikan folder output bin ada
mkdir -p bin

VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-s -w \
  -X github.com/rafialfauzan/layrd/internal/buildinfo.Version=$VERSION \
  -X github.com/rafialfauzan/layrd/internal/buildinfo.BuildTime=$BUILD_TIME \
  -X github.com/rafialfauzan/layrd/internal/buildinfo.GitCommit=$GIT_COMMIT"

echo "Building Layrd $VERSION ($GIT_COMMIT)..."

# Build untuk Linux
GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -o bin/layrd ./cmd/server
echo "  ✅ Linux   → bin/layrd"

# Build untuk Windows (mode GUI console + System Tray tanpa jendela CMD bawaan)
if [ -f "cmd/server/icon.ico" ] && command -v windres >/dev/null 2>&1; then
  echo '1 ICON "icon.ico"' | windres --target=pe-x86-64 -I cmd/server -O coff -o cmd/server/rsrc.syso
fi
GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS -H=windowsgui" -o bin/layrd_"$VERSION"_windows_amd64.exe ./cmd/server
echo "  ✅ Windows → bin/layrd_"$VERSION"_windows_amd64.exe"

echo ""
echo "Build selesai! Binary tersimpan di folder bin/"
