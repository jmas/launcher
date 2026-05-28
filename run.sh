#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

BIN="${BIN:-launcher}"

if [[ ! -x "$BIN" ]]; then
  echo "run.sh: $BIN not found; run ./build.sh first" >&2
  exit 1
fi

# Load local .env if present (project-root). Format must be shell-compatible:
# KEY=value (quotes ok), lines starting with # are comments.
if [[ -f ".env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source ".env"
  set +a
fi

# Language from setup mode (overrides LAUNCHER_LANG in .env). Override: LAUNCHER_LANG_CONFIG
LANG_SH="${LAUNCHER_LANG_CONFIG:-$ROOT/lang.sh}"
if [[ -f "$LANG_SH" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$LANG_SH"
  set +a
fi

# WiFi credentials from setup mode (see docs/wifi-setup.md). Override: LAUNCHER_WIFI_CONFIG
WIFI_SH="${LAUNCHER_WIFI_CONFIG:-$ROOT/wifi.sh}"
if [[ -f "$WIFI_SH" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$WIFI_SH"
  set +a
fi

# Larger UI (spacing, thumbnails, fonts). Override: LAUNCHER_UI_SCALE=1 ./run.sh
export LAUNCHER_UI_SCALE="${LAUNCHER_UI_SCALE:-1.575}"
# Menu background image strength (0…1). Override: LAUNCHER_BG_OPACITY=0.5 ./run.sh
export LAUNCHER_BG_OPACITY="${LAUNCHER_BG_OPACITY:-0.5}"
# UI surface opacity (0…1, 1 = solid): selected row bg, scrollbar track, separators, icon borders.
export LAUNCHER_UI_SURFACE_OPACITY="${LAUNCHER_UI_SURFACE_OPACITY:-0.25}"
# Soft UI opacity (0…1, 1 = solid): muted text, footer hint, scrollbar thumb.
export LAUNCHER_UI_SOFT_OPACITY="${LAUNCHER_UI_SOFT_OPACITY:-0.75}"
# Windowed mode for dev (default: fullscreen). Example: LAUNCHER_WINDOWED=1 ./run.sh
# Optional size: LAUNCHER_WINDOW_W=1280 LAUNCHER_WINDOW_H=720
export LAUNCHER_WINDOWED="${LAUNCHER_WINDOWED:-0}"
export LAUNCHER_LANG="${LAUNCHER_LANG:-uk}"
export LAUNCHER_LANGS_DIR="${LAUNCHER_LANGS_DIR:-$ROOT/langs}"
# Ensure the binary uses this repo's runners/ and assets even when launched from elsewhere.
export LAUNCHER_ROOT="${LAUNCHER_ROOT:-$ROOT}"
export LAUNCHER_RUNNERS_DIR="${LAUNCHER_RUNNERS_DIR:-$ROOT/runners}"
# Raylib + launcher logs: none | error | warn | info (default) | debug | trace | all
export LAUNCHER_LOG_LEVEL="${LAUNCHER_LOG_LEVEL:-warn}"
# LAN play from phone (QR → http://LAN-IP/): LAUNCHER_REMOTE=0 to disable; LAUNCHER_REMOTE_PIN=1234 for PIN
export LAUNCHER_REMOTE="${LAUNCHER_REMOTE:-1}"
export LAUNCHER_REMOTE_PIN="${LAUNCHER_REMOTE_PIN:-1234}"
# Menu/descriptor fetch timeout (seconds). 0 or unset = no limit. MPV video load: MPV_LAUNCHER_LOAD_TIMEOUT_SEC
# export LAUNCHER_MENU_LOAD_TIMEOUT_SEC=600
# Loader appears after this delay (default 100 s). 0 = show immediately. Milliseconds: LAUNCHER_LOAD_UI_DELAY_MS=500
# export LAUNCHER_LOAD_UI_DELAY_SEC=100
# mpv resume: MPV_LAUNCHER_RESUME=0 to disable; watch-later dir: MPV_LAUNCHER_WATCH_LATER_DIR
# mpv UI: ModernX OSC via misc/mpv (default on); MPV_LAUNCHER_MODERNX=0 for stock mpv

if [[ $# -eq 0 ]]; then
  # Default start source (menu path or URL).
  # Override: LAUNCHER_MENU=content/manu.json ./run.sh
  set -- "${LAUNCHER_MENU:-content/menu.json}"
fi

exec "./$BIN" "$@"
