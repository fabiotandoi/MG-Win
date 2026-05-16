# MG-Win

MG-Win is the Windows-focused fork of MonkeeGames.

This repository contains the Windows/Linux desktop UI scaffold, the shared Go backend (`mg-core`), build scripts, templates, and empty runtime folders. It does not include ROMs, BIOS files, RetroArch runtimes, RetroArch cores, saves, states, or copyrighted material.

## Project Shape

```text
MG-Win/
  core/                 # Go backend CLI: mg-core.exe
  ui/tauri/             # Windows/Linux desktop UI
  config/               # settings template and games example
  roms/                 # user ROMs, ignored by Git
  images/               # user media, ignored by Git
  cores/                # libretro Windows cores, ignored by Git
  tools/                # mg-core.exe and RetroArch runtime, ignored by Git
  saves/                # user saves, ignored by Git
  states/               # user states, ignored by Git
  scripts/              # build/package helpers
```

The macOS SwiftUI app is intentionally not part of this fork. The macOS project remains separate in `MonkeeGames`.

## Requirements on Windows

- Windows 11
- Go
- Node.js LTS
- Rust stable
- Tauri v2 prerequisites for Windows
- Git Bash or WSL if using the existing `.sh` helper scripts

## Build mg-core

From the repo root:

```bash
./scripts/build-core-platform.sh windows-x64
```

Expected output:

```text
dist/build/windows-x64/tools/mg-core.exe
```

## Build the Tauri UI

```bash
cd ui/tauri
npm install
npm run tauri:build
```

The generated Windows bundles are produced by Tauri under:

```text
ui/tauri/src-tauri/target/release/bundle/
```

## Portable Runtime Layout

A portable Windows test package should eventually look like this:

```text
MonkeeGames/
  MonkeeGames.exe
  tools/
    mg-core.exe
    RetroArch/
      retroarch.exe
  config/
    games.json
    settings.json
  roms/
  images/
  cores/
  saves/
  states/
```

RetroArch for Windows and Windows `.dll` cores must be added to the Windows package, not copied from the macOS project.

## Current Status

This fork is prepared as a clean Windows project base. Next steps are:

1. test `mg-core.exe` build on Windows;
2. test the Tauri UI on Windows;
3. align the Tauri UI visually with the SwiftUI app;
4. create a portable `.zip` package for testers.
