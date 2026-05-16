#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TAURI_DIR="$PROJECT_ROOT/ui/tauri"

if ! command -v cargo >/dev/null 2>&1; then
  echo "Error: Rust/Cargo is required for Tauri builds."
  exit 1
fi

echo "Building Tauri app for host platform..."

"$SCRIPT_DIR/build-mg-core.sh"

(
  cd "$TAURI_DIR"
  npm install
  npm run tauri:build
)

echo "Tauri host build completed."
