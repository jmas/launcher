#!/usr/bin/env bash
# Plays type:"nes_game" descriptor JSON via RetroArch (fceumm) or fceux.
# Invoked by the launcher: runners/nes_game.sh /path/to/descriptor.json
#
# Input: NES_INPUT=keyboard (default) | tv
#   keyboard — arrows, Z/A, X/B, Enter start, RShift select, Esc quit (fceux-style)
#   tv       — arrows, Enter=A, Space=B, KpEnter start (IR remote / launcher keys)
# Env: NES_EMULATOR=auto|retroarch|fceux, NES_RETROARCH_CORE=path, NES_EXTRA_ARGS=…
#      NES_SAVE_STATE=1|0 — auto save/load last in-game snapshot (RetroArch only; default on)
#      NES_SAVE_DIR=path — override savestate/sram directory (default: $TMPDIR/launcher/nes-saves)
# Descriptor: set "downloadable": true to fetch "url" into a temp file before this script runs (launcher).
set -euo pipefail

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

NES_INSTALL_CORE=0
if [[ "${1:-}" == "--install-core" ]]; then
  NES_INSTALL_CORE=1
else
  DESC="${1:?usage: nes_game.sh <descriptor.json or https://…/game.json>}"
fi

DESC_SOURCE="${LAUNCHER_DESCRIPTOR_SOURCE:-$DESC}"
TEMP_DESC=""

# Status for the launcher UI (parsed from stderr) and human-readable log lines.
launcher_status() {
  echo "LAUNCHER_STATUS: $*" >&2
}

# Read a localized string from langs/*.json when possible.
lang_string() {
  local key="$1" fallback="$2"
  if [[ -n "${LAUNCHER_LANGS_DIR:-}" ]] && command -v python3 >/dev/null 2>&1; then
    local lang langfile
    lang="$(echo "${LAUNCHER_LANG:-en}" | tr '[:upper:]' '[:lower:]')"
    [[ "$lang" == ua ]] && lang=uk
    langfile="${LAUNCHER_LANGS_DIR}/${lang}.json"
    if [[ -f "$langfile" ]]; then
      # Don't let translation lookup crash the runner under set -e.
      local out=""
      out="$(
        python3 - "$langfile" "$key" "$fallback" 2>/dev/null <<'PY' || true
import json, sys
path, key, fallback = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path, encoding="utf-8") as f:
    d = json.load(f)
v = d.get(key)
if not isinstance(v, str) or not v.strip():
    v = fallback
print(v)
PY
      )"
      if [[ -n "${out:-}" ]]; then
        echo "$out"
        return 0
      fi
    fi
  fi
  echo "$fallback"
}

# Ensure any unexpected bash failure is shown to the user as an ERROR line.
# Note: the launcher only shows this after the emulator exits (the runner must finish first).
trap '
  rc=$?
  cmd="${BASH_COMMAND:-}"
  msg="$(lang_string "runner_nes_failed" "NES runner failed")"
  if [[ -n "$cmd" ]]; then
    fail "${msg} (rc=${rc}, line ${LINENO}): ${cmd}"
  else
    fail "${msg} (rc=${rc}, line ${LINENO})."
  fi
' ERR

# BSD/macOS mktemp only substitutes trailing XXXXXX (not *.suffix in the template).
launcher_mktemp() {
  local suffix="${1:-}" base path
  base="$(mktemp "${TMPDIR:-/tmp}/nes-launcher.XXXXXX")"
  if [[ -n "$suffix" ]]; then
    path="${base}${suffix}"
    mv "$base" "$path"
    echo "$path"
  else
    echo "$base"
  fi
}

ensure_local_descriptor() {
  if [[ "$DESC" =~ ^https?:// ]]; then
    DESC_SOURCE="$DESC"
    if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
      fail "Descriptor is a URL but curl/wget is not installed."
    fi
    TEMP_DESC="$(launcher_mktemp ".json")"
    launcher_status "Downloading game descriptor…"
    echo "Downloading game descriptor…" >&2
    if command -v curl >/dev/null 2>&1; then
      curl -fsSL --max-time 60 -o "$TEMP_DESC" "$DESC" || fail "Could not download game descriptor."
    else
      wget -q -O "$TEMP_DESC" "$DESC" || fail "Could not download game descriptor."
    fi
    DESC="$TEMP_DESC"
  fi
}

json_field() {
  local file="$1" key="$2"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$file" "$key" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    d = json.load(f)
v = d.get(sys.argv[2], "")
if v is None:
    v = ""
print(v if isinstance(v, str) else str(v))
PY
    return
  fi
  if command -v jq >/dev/null 2>&1; then
    jq -r --arg k "$key" '.[$k] // ""' "$file"
    return
  fi
  fail "Cannot read the game file (install python3 or jq)."
}

if [[ "$NES_INSTALL_CORE" -eq 0 ]]; then
  ensure_local_descriptor
  TYPE="$(json_field "$DESC" type | tr '[:upper:]' '[:lower:]' | tr -d '[:space:]')"
  if [[ "$TYPE" != "nes_game" ]]; then
    fail "This file is not a valid NES game descriptor (type must be \"nes_game\")."
  fi

  ROM_REF="$(json_field "$DESC" url | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  TITLE="$(json_field "$DESC" title)"
  REGION="$(json_field "$DESC" region | tr '[:upper:]' '[:lower:]' | tr -d '[:space:]')"
  if [[ -z "$ROM_REF" ]]; then
    fail "This game has no ROM path (url)."
  fi
fi

resolve_rom_path() {
  local ref="$1"
  if [[ "$ref" =~ ^https?:// ]]; then
    echo "$ref"
    return
  fi
  if [[ "$ref" = /* ]]; then
    echo "$ref"
    return
  fi
  local base="${DESC_SOURCE:-$DESC}"
  if [[ "$base" =~ ^https?:// ]]; then
    if command -v python3 >/dev/null 2>&1; then
      python3 - "$base" "$ref" <<'PY'
from urllib.parse import urljoin
import sys
print(urljoin(sys.argv[1], sys.argv[2]))
PY
      return
    fi
    fail "Relative ROM path needs python3 when the descriptor is a URL."
  fi
  base="$(cd "$(dirname "$DESC")" && pwd)"
  echo "${base}/${ref}"
}

TEMP_ROM=""
INPUT_CFG=""
FCEUMM_OPT=""
FCEUMM_OPT_BACKUP=""

fceumm_opt_path() {
  case "$(uname -s)" in
    Darwin) echo "$HOME/Library/Application Support/RetroArch/config/FCEUmm/FCEUmm.opt" ;;
    *) echo "${XDG_CONFIG_HOME:-$HOME/.config}/retroarch/config/FCEUmm/FCEUmm.opt" ;;
  esac
}

# PAL/Dendy homebrew: set FCEUmm region for this run only, restore on exit.
fceumm_region_begin() {
  case "${REGION:-}" in
    pal|dendy) ;;
    *) return 0 ;;
  esac
  FCEUMM_OPT="$(fceumm_opt_path)"
  [[ -f "$FCEUMM_OPT" ]] || return 0
  FCEUMM_OPT_BACKUP="$(launcher_mktemp ".opt.bak")"
  cp "$FCEUMM_OPT" "$FCEUMM_OPT_BACKUP"
  if grep -q '^fceumm_region' "$FCEUMM_OPT"; then
    sed -i.bak 's/^fceumm_region.*/fceumm_region = "Dendy"/' "$FCEUMM_OPT" 2>/dev/null \
      || sed -i '' 's/^fceumm_region.*/fceumm_region = "Dendy"/' "$FCEUMM_OPT"
    rm -f "${FCEUMM_OPT}.bak"
  else
    printf '\nfceumm_region = "Dendy"\n' >>"$FCEUMM_OPT"
  fi
}

fceumm_region_end() {
  [[ -n "$FCEUMM_OPT_BACKUP" && -f "$FCEUMM_OPT_BACKUP" && -n "$FCEUMM_OPT" ]] || return 0
  mv -f "$FCEUMM_OPT_BACKUP" "$FCEUMM_OPT"
  FCEUMM_OPT_BACKUP=""
}

cleanup() {
  # Cleanup must never trigger the ERR trap; many checks are expected to be false.
  trap - ERR
  set +e
  fceumm_region_end
  if [[ -n "${INPUT_CFG:-}" && -f "$INPUT_CFG" ]]; then
    rm -f "$INPUT_CFG"
  fi
  if [[ -n "${TEMP_ROM:-}" && -f "$TEMP_ROM" ]]; then
    rm -f "$TEMP_ROM"
  fi
  if [[ -n "${TEMP_DESC:-}" && -f "$TEMP_DESC" ]]; then
    rm -f "$TEMP_DESC"
  fi
}
trap cleanup EXIT

fetch_remote_rom() {
  local url="$1"
  local ext=".nes"
  if [[ "$url" =~ \.(nes|NES|zip|ZIP)(\?|$) ]]; then
    ext="${url##*.}"
    ext=".${ext%%\?*}"
  fi
  TEMP_ROM="$(launcher_mktemp "${ext}")"
  launcher_status "Downloading game…"
  echo "Downloading game…" >&2
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --max-time 120 -o "$TEMP_ROM" "$url" || fail "Could not download ROM."
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$TEMP_ROM" "$url" || fail "Could not download ROM."
  else
    fail "ROM is a URL but curl/wget is not installed."
  fi
  ROM="$TEMP_ROM"
}

if [[ "$NES_INSTALL_CORE" -eq 0 ]]; then
  ROM="$(resolve_rom_path "$ROM_REF")"
  if [[ "$ROM" =~ ^https?:// ]]; then
    fetch_remote_rom "$ROM"
  elif [[ ! -f "$ROM" ]]; then
    fail "ROM file not found: $ROM"
  fi
fi

# --- RetroArch config (input, notifications, optional save state) ---
nes_save_state_enabled() {
  local v="${NES_SAVE_STATE:-1}"
  v="$(echo "$v" | tr '[:upper:]' '[:lower:]')"
  case "$v" in
    0|false|no|off) return 1 ;;
    *) return 0 ;;
  esac
}

retroarch_saves_dir() {
  if [[ -n "${NES_SAVE_DIR:-}" ]]; then
    echo "${NES_SAVE_DIR}"
    return
  fi
  echo "${TMPDIR:-/tmp}/launcher/nes-saves"
}

write_retroarch_cfg() {
  local out="$1"
  local profile saves_dir
  profile="$(echo "${NES_INPUT:-keyboard}" | tr '[:upper:]' '[:lower:]')"
  {
    cat <<'EOF'
# Generated by launcher runners/nes_game.sh
video_shader_enable = "false"
EOF
    cat <<'EOF'
input_overlay_enable = "false"
input_autodetect_enable = "true"
# No filename / "content loaded" banner when the ROM starts (RetroArch notifications).
notification_show_content_load = "false"
notification_show_content_load_auto_hide = "false"
menu_show_load_content_animation = "false"
notification_show_content_dir = "false"
input_player1_up = "up"
input_player1_down = "down"
input_player1_left = "left"
input_player1_right = "right"
input_enable_hotkey = "enter"
input_exit_emulator = "escape"
input_menu_toggle = "nul"
input_toggle_fast_forward = "nul"
input_toggle_slowmotion = "nul"
input_toggle_pause = "nul"
input_screenshot = "nul"
input_reset = "nul"
input_rewind = "nul"
# Turbo modifier (keyboard): hold turbo + press a button to turbo it.
# (e.g. A+Z for Turbo A, A+X for Turbo B)
input_player1_turbo = "a"
EOF
    if nes_save_state_enabled; then
      saves_dir="$(retroarch_saves_dir)"
      mkdir -p "${saves_dir}/states" "${saves_dir}/sram"
      cat <<EOF
# Resume where you left off: snapshot on quit, reload on next launch.
savestate_auto_save = "true"
savestate_auto_load = "true"
savestate_directory = "${saves_dir}/states"
savefile_directory = "${saves_dir}/sram"
autosave_interval = "10"
EOF
    fi
    case "$profile" in
      tv)
        cat <<'EOF'
input_player1_a = "return"
input_player1_b = "space"
input_player1_start = "enter"
input_player1_select = "escape"
EOF
        ;;
      keyboard|*)
        cat <<'EOF'
input_player1_a = "z"
input_player1_b = "x"
input_player1_start = "enter"
input_player1_select = "escape"
EOF
        ;;
    esac
  } >"$out"
}

# retroarch_bin — CLI on Linux/PATH, or RetroArch.app on macOS (Homebrew cask).
retroarch_bin() {
  if command -v retroarch >/dev/null 2>&1; then
    command -v retroarch
    return 0
  fi
  local app="/Applications/RetroArch.app/Contents/MacOS/RetroArch"
  if [[ -x "$app" ]]; then
    echo "$app"
    return 0
  fi
  return 1
}

retroarch_cores_dir() {
  if [[ -n "${NES_RETROARCH_CORES_DIR:-}" ]]; then
    echo "${NES_RETROARCH_CORES_DIR}"
    return
  fi
  case "$(uname -s)" in
    Darwin) echo "$HOME/Library/Application Support/RetroArch/cores" ;;
    *) echo "${XDG_CONFIG_HOME:-$HOME/.config}/retroarch/cores" ;;
  esac
}

retroarch_binary_arch() {
  local bin="$1"
  local info
  info="$(file -b "$bin" 2>/dev/null || true)"
  if [[ "$info" == *arm64* ]]; then
    echo arm64
  elif [[ "$info" == *x86_64* || "$info" == *i386* ]]; then
    echo x86_64
  else
    case "$(uname -m)" in
      arm64|aarch64) echo arm64 ;;
      *) echo x86_64 ;;
    esac
  fi
}

libretro_buildbot_zip_url() {
  local core_base="$1" # fceumm or nestopia
  local arch="$2"
  local ext
  case "$(uname -s)" in
    Darwin) ext=dylib ;;
    *) ext=so ;;
  esac
  local os_sub
  case "$(uname -s)" in
    Darwin) os_sub="apple/osx/${arch}" ;;
    Linux) os_sub="linux/${arch}" ;;
    *) return 1 ;;
  esac
  echo "https://buildbot.libretro.com/nightly/${os_sub}/latest/${core_base}_libretro.${ext}.zip"
}

find_retroarch_core() {
  if [[ -n "${NES_RETROARCH_CORE:-}" && -f "${NES_RETROARCH_CORE}" ]]; then
    echo "${NES_RETROARCH_CORE}"
    return 0
  fi
  local name dir core_dir
  core_dir="$(retroarch_cores_dir)"
  for name in fceumm_libretro.so fceumm_libretro.dylib nestopia_libretro.so nestopia_libretro.dylib; do
    if [[ -f "${core_dir}/${name}" ]]; then
      echo "${core_dir}/${name}"
      return 0
    fi
    for dir in \
      /usr/lib/libretro \
      /usr/lib/aarch64-linux-gnu/libretro \
      /usr/lib/arm-linux-gnueabihf/libretro \
      /usr/lib64/libretro \
      /usr/local/lib/libretro \
      /opt/homebrew/lib/libretro \
      /usr/local/libexec/retroarch/cores \
      "$HOME/.config/retroarch/cores" \
      "$HOME/Library/Application Support/RetroArch/cores"; do
      if [[ -f "${dir}/${name}" ]]; then
        echo "${dir}/${name}"
        return 0
      fi
    done
  done
  return 1
}

download_retroarch_core() {
  local ra_bin="$1"
  local arch core_dir zip url tmp name ext
  arch="$(retroarch_binary_arch "$ra_bin")"
  core_dir="$(retroarch_cores_dir)"
  mkdir -p "$core_dir"
  case "$(uname -s)" in
    Darwin) ext=dylib ;;
    *) ext=so ;;
  esac
  for name in fceumm nestopia; do
    url="$(libretro_buildbot_zip_url "$name" "$arch")" || continue
    tmp="$(launcher_mktemp ".zip")"
    if ! curl -fsSL --max-time 120 -o "$tmp" "$url"; then
      rm -f "$tmp"
      continue
    fi
    if unzip -o -q "$tmp" -d "$core_dir"; then
      rm -f "$tmp"
      if [[ -f "${core_dir}/${name}_libretro.${ext}" ]]; then
        echo "${core_dir}/${name}_libretro.${ext}"
        return 0
      fi
    fi
    rm -f "$tmp"
  done
  return 1
}

ensure_retroarch_core() {
  local core
  if core="$(find_retroarch_core)"; then
    echo "$core"
    return 0
  fi
  local ra_bin
  ra_bin="$(retroarch_bin)" || return 1
  download_retroarch_core "$ra_bin"
}

run_retroarch() {
  local RA_BIN
  RA_BIN="$(retroarch_bin)" || return 127
  local core
  core="$(ensure_retroarch_core)" || fail "RetroArch NES core not found (could not download). Open RetroArch → Online Updater → Core Downloader, or run: runners/nes_game.sh --install-core"

  fceumm_region_begin

  INPUT_CFG="$(launcher_mktemp ".cfg")"
  write_retroarch_cfg "$INPUT_CFG"
  local -a ARGS=(--fullscreen -L "$core" "$ROM" --appendconfig "$INPUT_CFG")
  if [[ -n "${NES_EXTRA_ARGS:-}" ]]; then
    # shellcheck disable=SC2206
    local EXTRA=($NES_EXTRA_ARGS)
    ARGS+=("${EXTRA[@]}")
  fi

  "$RA_BIN" "${ARGS[@]}" </dev/null
}

run_fceux() {
  command -v fceux >/dev/null 2>&1 || return 127
  # fceux defaults match keyboard profile (Z/X, arrows, Enter, Esc). TV: use NES_INPUT=tv + RetroArch.
  local -a ARGS=(--nogui --fullscreen "$ROM")
  case "${REGION:-}" in
    pal|dendy) ARGS+=(--pal) ;;
  esac
  if [[ -n "${NES_EXTRA_ARGS:-}" ]]; then
    # shellcheck disable=SC2206
    local EXTRA=($NES_EXTRA_ARGS)
    ARGS+=("${EXTRA[@]}")
  fi
  fceux "${ARGS[@]}" </dev/null
}

pick_emulator() {
  local mode="${NES_EMULATOR:-auto}"
  mode="$(echo "$mode" | tr '[:upper:]' '[:lower:]')"
  case "$mode" in
    retroarch) echo retroarch ;;
    fceux) echo fceux ;;
    auto|"") echo auto ;;
    *) fail "Unknown NES_EMULATOR=$mode (use auto, retroarch, or fceux)." ;;
  esac
}

run_emulator() {
  local which="$1"
  case "$which" in
    retroarch)
      run_retroarch
      ;;
    fceux)
      run_fceux
      ;;
    auto)
      if retroarch_bin >/dev/null 2>&1; then
        run_retroarch
      elif command -v fceux >/dev/null 2>&1; then
        run_fceux
      else
        fail "No NES emulator found. Install RetroArch (brew install --cask retroarch) or fceux. See scripts/install-nes-emulator.sh."
      fi
      ;;
  esac
}

if [[ "$NES_INSTALL_CORE" -eq 1 ]]; then
  if ! RA_BIN="$(retroarch_bin)"; then
    fail "RetroArch not found. On macOS: brew install --cask retroarch"
  fi
  core="$(ensure_retroarch_core)" || fail "Could not install NES core for RetroArch."
  echo "RetroArch: $RA_BIN"
  echo "NES core:  $core"
  exit 0
fi

# Optional OSD title (stderr only; emulator has no IPC like mpv)
if [[ -n "${TITLE:-}" ]]; then
  echo "nes_game: $TITLE" >&2
fi

emu_code=0
emu="$(pick_emulator)"
case "$emu" in
  retroarch) launcher_status "$(lang_string "runner_nes_starting_retroarch" "Starting RetroArch…")" ;;
  fceux) launcher_status "$(lang_string "runner_nes_starting_emulator" "Starting emulator…")" ;;
  *) launcher_status "$(lang_string "runner_nes_starting_game" "Starting game…")" ;;
esac
launcher_status hide
# Avoid ERR trap on normal quit codes; we classify exit codes ourselves below.
old_err_trap="$(trap -p ERR || true)"
trap - ERR
set +e
run_emulator "$emu"
emu_code=$?
set -e
if [[ -n "${old_err_trap:-}" ]]; then
  eval "$old_err_trap"
fi
if [[ "$emu_code" -eq 0 ]]; then
  exit 0
fi
if [[ "$emu_code" -eq 127 ]]; then
  fail "NES emulator executable not found."
fi
# RetroArch returns 1 on normal Quit (Esc) — not a failure for the launcher.
if [[ "$emu_code" -eq 1 ]]; then
  exit 0
fi
fail "The game ended with an error."
