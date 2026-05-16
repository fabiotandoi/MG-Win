#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
CORE_DIR="$PROJECT_ROOT/core"
OUTPUT="${MG_CORE_OUTPUT:-$PROJECT_ROOT/dist/build/host/tools/mg-core}"

echo "Building mg-core..."

mkdir -p "$(dirname "$OUTPUT")"

(
  cd "$CORE_DIR"
  go build -trimpath -o "$OUTPUT" ./cmd/mg-core
)

chmod +x "$OUTPUT"

echo "Built: $OUTPUT"
