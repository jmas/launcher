#!/usr/bin/env bash
# Install RetroArch (+ fceumm core) and demo NES ROMs for runners/nes_game.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=scripts/lib/common.sh
source "$ROOT/scripts/lib/common.sh"

note "NES emulator and demo ROMs ($ROOT)"

case "$(os_name)" in
  Linux) install_retroarch_linux ;;
  Darwin) install_retroarch_darwin ;;
  *)
    echo "Unsupported OS: $(os_name). Install retroarch + fceumm or fceux manually." >&2
    exit 1
    ;;
esac

# Download fceumm core if missing (macOS cask has no CLI on PATH; Linux may already have core)
bash "$ROOT/runners/nes_game.sh" --install-core

ROMS_DIR="$ROOT/content/nes/roms"
mkdir -p "$ROMS_DIR"

download_nes_rom() {
  local dest="$1" url="$2" label="$3"
  if [[ -f "$dest" ]]; then
    note "ROM OK: $(basename "$dest")"
    return 0
  fi
  if ! has_cmd curl; then
    install_utils
  fi
  note "Downloading $label…"
  curl -fsSL --max-time 120 -o "$dest" "$url"
}

download_nes_rom "$ROMS_DIR/mario.nes" \
  "https://github.com/captain-http/flappy-paratroopa-nes/releases/download/v1.0/Flappy.Paratroopa.World.Unl.nes" \
  "Flappy Paratroopa"
download_nes_rom "$ROMS_DIR/nova.nes" \
  "https://github.com/NovaSquirrel/NovaTheSquirrel/releases/download/v1.0.6a/nova.nes" \
  "Nova the Squirrel"
download_nes_rom "$ROMS_DIR/roborun.nes" \
  "https://github.com/jones-hm/roborun-nes/releases/download/1.1/RoboRun-NES_1.1.nes" \
  "RoboRun"
download_nes_rom "$ROMS_DIR/jeznes.nes" \
  "https://github.com/boingoing/jeznes/releases/download/v0.4.0-alpha/jeznes.nes" \
  "JezNES"
download_nes_rom "$ROMS_DIR/snake.nes" \
  "https://github.com/sebastiandine/openNES-Snake/releases/download/v1.0.9/openNES-Snake-1.0.9.nes" \
  "openNES-Snake"

note "ROMs in $ROMS_DIR — descriptors in $ROOT/content/nes/*.json"
note "NES emulator ready."
