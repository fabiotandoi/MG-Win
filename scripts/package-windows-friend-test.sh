#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TARGET="windows-x64"
BUILD_DIR="$PROJECT_ROOT/dist/build/$TARGET-friend-test"
PACKAGE_DIR="$BUILD_DIR/MonkeeGames"
OUTPUT_ZIP="$PROJECT_ROOT/dist/packages/MonkeeGames-windows-x64-friend-test.zip"
RUNTIME_DIR="$PROJECT_ROOT/vendor/retroarch/runtime/$TARGET/RetroArch-Win64"

echo "Packaging MonkeeGames Windows friend test zip..."

"$SCRIPT_DIR/build-core-platform.sh" "$TARGET"
"$SCRIPT_DIR/download-retroarch-runtime.sh" "$TARGET"

if [[ ! -f "$PROJECT_ROOT/config/games.json" ]]; then
  echo "Error: local config/games.json was not found."
  exit 1
fi

rm -rf "$PACKAGE_DIR"
mkdir -p \
  "$PACKAGE_DIR/tools" \
  "$PACKAGE_DIR/config" \
  "$PACKAGE_DIR/roms" \
  "$PACKAGE_DIR/images" \
  "$PACKAGE_DIR/bios" \
  "$PACKAGE_DIR/saves" \
  "$PACKAGE_DIR/states" \
  "$PACKAGE_DIR/cores" \
  "$PROJECT_ROOT/dist/packages"

cp "$PROJECT_ROOT/dist/build/$TARGET/tools/mg-core.exe" "$PACKAGE_DIR/tools/"
cp "$PROJECT_ROOT/config/games.json" "$PACKAGE_DIR/config/games.json"
cp "$PROJECT_ROOT/config/games.example.json" "$PACKAGE_DIR/config/games.example.json"
cp "$PROJECT_ROOT/roms/README.md" "$PACKAGE_DIR/roms/"

rsync -a "$PROJECT_ROOT/roms/" "$PACKAGE_DIR/roms/"
rsync -a "$PROJECT_ROOT/images/" "$PACKAGE_DIR/images/"
rsync -a "$PROJECT_ROOT/vendor/retroarch/runtime/$TARGET/" "$PACKAGE_DIR/tools/RetroArch/"

cp "$RUNTIME_DIR/cores/fbneo_libretro.dll" "$PACKAGE_DIR/cores/"
cp "$RUNTIME_DIR/cores/fceumm_libretro.dll" "$PACKAGE_DIR/cores/"
cp "$RUNTIME_DIR/cores/genesis_plus_gx_libretro.dll" "$PACKAGE_DIR/cores/"

python3 - "$PROJECT_ROOT/config/settings.json" "$PACKAGE_DIR/config/settings.json" <<'PY'
import json
import sys

source, destination = sys.argv[1:]
with open(source, "r", encoding="utf-8") as handle:
    settings = json.load(handle)

settings["coreBySystem"] = {
    "nes": "cores/fceumm_libretro.dll",
    "arcade": "cores/fbneo_libretro.dll",
    "megadrive": "cores/genesis_plus_gx_libretro.dll",
    "mastersystem": "cores/genesis_plus_gx_libretro.dll"
}

with open(destination, "w", encoding="utf-8") as handle:
    json.dump(settings, handle, indent=2)
    handle.write("\n")
PY

python3 - "$PACKAGE_DIR/config/games.json" <<'PY'
import json
import sys

games_file = sys.argv[1]
with open(games_file, "r", encoding="utf-8") as handle:
    games = json.load(handle)

core_by_system = {
    "nes": "cores/fceumm_libretro.dll",
    "arcade": "cores/fbneo_libretro.dll",
    "megadrive": "cores/genesis_plus_gx_libretro.dll",
    "mastersystem": "cores/genesis_plus_gx_libretro.dll"
}

for game in games:
    system = game.get("system", "")
    if system in core_by_system:
        game["core"] = core_by_system[system]

with open(games_file, "w", encoding="utf-8") as handle:
    json.dump(games, handle, indent=2)
    handle.write("\n")
PY

cat > "$PACKAGE_DIR/MonkeeGames.cmd" <<'CMD'
@echo off
setlocal
cd /d "%~dp0"
echo MONKEEGAMES WINDOWS TEST
echo.
tools\mg-core.exe validate
if errorlevel 1 (
  echo.
  echo Validation failed.
  pause
  exit /b 1
)
:menu
echo.
echo Available games:
tools\mg-core.exe list
echo.
set /p GAME_ID=Type game id to launch, or Q to quit: 
if /I "%GAME_ID%"=="Q" exit /b 0
if "%GAME_ID%"=="" goto menu
tools\mg-core.exe launch --id "%GAME_ID%"
goto menu
CMD

cat > "$PACKAGE_DIR/README-WINDOWS-TEST.txt" <<'TXT'
MONKEEGAMES WINDOWS TEST ZIP

1. Extract the full zip folder.
2. Open MonkeeGames.cmd.
3. Type one of the game ids shown in the list.
4. RetroArch should open and launch the selected game.

This test package includes local ROMs from the packager machine.
Do not redistribute unless you have rights for every included ROM.
TXT

rm -f "$OUTPUT_ZIP"
(
  cd "$BUILD_DIR"
  zip -qr "$OUTPUT_ZIP" MonkeeGames
)

echo "Built friend test package: $OUTPUT_ZIP"
