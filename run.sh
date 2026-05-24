#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

BIN="${BIN:-launcher}"

if [[ ! -x "$BIN" ]]; then
  echo "run.sh: $BIN not found; run ./build.sh first" >&2
  exit 1
fi

# Larger UI (spacing, thumbnails, fonts). Override: LAUNCHER_UI_SCALE=1 ./run.sh
export LAUNCHER_UI_SCALE="${LAUNCHER_UI_SCALE:-1.575}"
# Menu background image strength (0…1). Override: LAUNCHER_BG_OPACITY=0.5 ./run.sh
export LAUNCHER_BG_OPACITY="${LAUNCHER_BG_OPACITY:-0.35}"
# UI surface opacity (0…1, 1 = solid): selected row bg, scrollbar track, separators, icon borders.
export LAUNCHER_UI_SURFACE_OPACITY="${LAUNCHER_UI_SURFACE_OPACITY:-0.25}"
# Soft UI opacity (0…1, 1 = solid): muted text, footer hint, scrollbar thumb.
export LAUNCHER_UI_SOFT_OPACITY="${LAUNCHER_UI_SOFT_OPACITY:-0.75}"
export LAUNCHER_LANG="${LAUNCHER_LANG:-uk}"
export LAUNCHER_LANGS_DIR="${LAUNCHER_LANGS_DIR:-$ROOT/langs}"

if [[ $# -eq 0 ]]; then
  set -- content/menu.json
fi

exec "./$BIN" "$@"
