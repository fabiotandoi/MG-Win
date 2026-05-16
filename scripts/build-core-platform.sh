#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: ./scripts/build-core-platform.sh <darwin-arm64|windows-x64|linux-x64|linux-arm64>"
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TARGET="$1"

case "$TARGET" in
  darwin-arm64)
    GOOS_VALUE="darwin"
    GOARCH_VALUE="arm64"
    OUTPUT="$PROJECT_ROOT/tools/mg-core"
    ;;
  windows-x64)
    GOOS_VALUE="windows"
    GOARCH_VALUE="amd64"
    OUTPUT="$PROJECT_ROOT/dist/build/$TARGET/tools/mg-core.exe"
    ;;
  linux-x64)
    GOOS_VALUE="linux"
    GOARCH_VALUE="amd64"
    OUTPUT="$PROJECT_ROOT/dist/build/$TARGET/tools/mg-core"
    ;;
  linux-arm64)
    GOOS_VALUE="linux"
    GOARCH_VALUE="arm64"
    OUTPUT="$PROJECT_ROOT/dist/build/$TARGET/tools/mg-core"
    ;;
  *)
    echo "Error: unsupported target: $TARGET"
    exit 1
    ;;
esac

echo "Building mg-core for $TARGET..."

mkdir -p "$(dirname "$OUTPUT")"
(
  cd "$PROJECT_ROOT/core"
  GOOS="$GOOS_VALUE" GOARCH="$GOARCH_VALUE" go build -trimpath -o "$OUTPUT" ./cmd/mg-core
)

chmod +x "$OUTPUT" 2>/dev/null || true

echo "Built: $OUTPUT"
