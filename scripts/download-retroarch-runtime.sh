#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: ./scripts/download-retroarch-runtime.sh <windows-x64|linux-x64|linux-arm64>"
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TARGET="$1"
MANIFEST="$PROJECT_ROOT/vendor/retroarch/retroarch-platforms.json"
ARCHIVE_DIR="$PROJECT_ROOT/vendor/retroarch/archives/$TARGET"
RUNTIME_DIR="$PROJECT_ROOT/vendor/retroarch/runtime/$TARGET"

if ! command -v python3 >/dev/null 2>&1; then
  echo "Error: python3 was not found in PATH."
  exit 1
fi

if [[ "$TARGET" == "linux-arm64" ]]; then
  echo "RetroArch portable runtime is not downloaded for linux-arm64."
  echo "Install RetroArch on the target system or provide a dedicated ARM64 runtime manually."
  exit 0
fi

RETROARCH_URL="$(python3 - "$MANIFEST" "$TARGET" <<'PY'
import json
import sys
manifest, target = sys.argv[1:]
with open(manifest, "r", encoding="utf-8") as handle:
    data = json.load(handle)
print(data["platforms"][target]["retroarch"])
PY
)"

CORES_URL="$(python3 - "$MANIFEST" "$TARGET" <<'PY'
import json
import sys
manifest, target = sys.argv[1:]
with open(manifest, "r", encoding="utf-8") as handle:
    data = json.load(handle)
print(data["platforms"][target].get("cores", ""))
PY
)"

mkdir -p "$ARCHIVE_DIR" "$RUNTIME_DIR"

download() {
  local url="$1"
  local output="$2"
  if [[ -f "$output" ]]; then
    echo "Using cached archive: $output"
    return
  fi
  echo "Downloading: $url"
  curl -L --fail --retry 3 --output "$output" "$url"
}

extract_archive() {
  local archive="$1"
  echo "Extracting: $archive"
  bsdtar -xf "$archive" -C "$RUNTIME_DIR"
}

RETROARCH_ARCHIVE="$ARCHIVE_DIR/RetroArch.7z"
download "$RETROARCH_URL" "$RETROARCH_ARCHIVE"
extract_archive "$RETROARCH_ARCHIVE"

if [[ -n "$CORES_URL" ]]; then
  CORES_ARCHIVE="$ARCHIVE_DIR/RetroArch_cores.7z"
  download "$CORES_URL" "$CORES_ARCHIVE"
  extract_archive "$CORES_ARCHIVE"
fi

echo "RetroArch runtime prepared: $RUNTIME_DIR"
