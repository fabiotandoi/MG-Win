# MG-Win Tauri UI

This is the Windows desktop UI for MG-Win.

It is intentionally separate from the macOS SwiftUI app in the main MonkeeGames project. The shared backend remains `mg-core`, built from the Go code in `core/`.

## Requirements

- Windows 11
- Node.js LTS
- Rust stable
- Tauri v2 prerequisites for Windows
- Go for building `mg-core.exe`

## Development

```bash
cd ui/tauri
npm install
npm run tauri
```

## Build

```bash
cd ui/tauri
npm run tauri:build
```

Tauri creates Windows bundles under:

```text
ui/tauri/src-tauri/target/release/bundle/
```

The Windows runtime package must include `tools/mg-core.exe`, RetroArch for Windows, Windows `.dll` cores, and user-owned local ROM/media files.
