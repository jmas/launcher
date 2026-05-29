#!/usr/bin/env bash
# Plays a type:"video" descriptor JSON via mpv. Invoked by the launcher as:
#   runners/video.sh /absolute/or/relative/path/to/descriptor.json
# Exit 0 on success; non-zero on failure (message on stderr).
#
# Resume playback (default on):
#   MPV_LAUNCHER_RESUME=1|0 — save position on quit, continue on next open of the same URL/file
#   MPV_LAUNCHER_WATCH_LATER_DIR — watch-later configs (default: ~/.cache/launcher/watch-later)
set -euo pipefail

fail() {
  echo "ERROR: $*" >&2
  exit 1
}

# Status for the launcher UI (parsed from stderr).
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
trap '
  rc=$?
  cmd="${BASH_COMMAND:-}"
  msg="$(lang_string "runner_video_failed" "Video runner failed")"
  if [[ -n "$cmd" ]]; then
    fail "${msg} (rc=${rc}, line ${LINENO}): ${cmd}"
  else
    fail "${msg} (rc=${rc}, line ${LINENO})."
  fi
' ERR

# BSD/macOS mktemp only substitutes trailing XXXXXX (not *.suffix in the template).
launcher_mktemp() {
  local suffix="${1:-}" base path
  base="$(mktemp "${TMPDIR:-/tmp}/launcher-video.XXXXXX")"
  if [[ -n "$suffix" ]]; then
    path="${base}${suffix}"
    mv "$base" "$path"
    echo "$path"
  else
    echo "$base"
  fi
}

DESC="${1:?usage: video.sh <descriptor.json>}"

if ! command -v mpv >/dev/null 2>&1; then
  fail "mpv is not installed. Run scripts/install-video.sh or scripts/install-all.sh."
fi

launcher_status "$(lang_string "runner_video_starting" "Starting video…")"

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
  fail "Cannot read the video file (install python3 or jq)."
}

# One JSON parse for type/url/title (faster than three separate python3 invocations).
read_video_descriptor() {
  local file="$1"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$file" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    d = json.load(f)
t = d.get("type", "")
u = d.get("url", "")
title = d.get("title", "")
for v in (t, u, title):
    if v is None:
        v = ""
    if not isinstance(v, str):
        v = str(v)
    print(v)
PY
    return 0
  fi
  if command -v jq >/dev/null 2>&1; then
    jq -r '.type // "", .url // "", .title // ""' "$file"
    return 0
  fi
  return 1
}

_desc_lines=0
while IFS= read -r _line; do
  case "$_desc_lines" in
    0) TYPE="$_line" ;;
    1) URL="$_line" ;;
    2) TITLE="$_line" ;;
  esac
  _desc_lines=$((_desc_lines + 1))
done < <(read_video_descriptor "$DESC" 2>/dev/null || true)
unset _line
if [[ "$_desc_lines" -lt 3 ]]; then
  TYPE="$(json_field "$DESC" type)"
  URL="$(json_field "$DESC" url)"
  TITLE="$(json_field "$DESC" title)"
fi
unset _desc_lines
TYPE="$(echo "$TYPE" | tr '[:upper:]' '[:lower:]' | tr -d '[:space:]')"
URL="$(echo "$URL" | tr -d '[:space:]')"
if [[ "$TYPE" != "video" ]]; then
  fail "This file is not a valid video descriptor."
fi
if [[ -z "$URL" ]]; then
  fail "This video has no playback address (URL)."
fi

is_youtube_url() {
  local u
  u="$(echo "$1" | tr '[:upper:]' '[:lower:]')"
  [[ "$u" == *youtube.com* || "$u" == *youtu.be* ]]
}

needs_ytdl_url() {
  local u
  u="$(echo "$1" | tr '[:upper:]' '[:lower:]')"
  if is_youtube_url "$u"; then
    return 0
  fi
  case "$u" in
    http://*|https://*)
      case "$u" in
        *.m3u8*|*.mp4*|*.webm*|*.mkv*|*.mov*|*.avi*) return 1 ;;
      esac
      return 0
      ;;
  esac
  return 1
}

if needs_ytdl_url "$URL"; then
  if ! command -v yt-dlp >/dev/null 2>&1 && ! command -v youtube-dl >/dev/null 2>&1; then
    fail "Online page playback requires yt-dlp. Run scripts/install-video.sh or scripts/install-all.sh."
  fi
fi

load_timeout_sec() {
  local v="${MPV_LAUNCHER_LOAD_TIMEOUT_SEC:-10}"
  if [[ "$v" =~ ^[0-9]+$ ]]; then
    echo "$v"
  else
    echo 10
  fi
}

load_watchdog_enabled() {
  [[ "${MPV_LAUNCHER_LOAD_WATCHDOG:-}" != "0" ]]
}

feedback_enabled() {
  [[ "${MPV_LAUNCHER_FEEDBACK:-}" != "0" ]]
}

stats_overlay_enabled() {
  [[ "${MPV_LAUNCHER_STATS_OVERLAY:-}" == "1" ]]
}

debug_enabled() {
  [[ "${MPV_LAUNCHER_DEBUG:-}" == "1" ]]
}

video_resume_enabled() {
  local v="${MPV_LAUNCHER_RESUME:-1}"
  [[ "$v" != "0" && "$v" != "false" && "$v" != "no" ]]
}

watch_later_directory() {
  if [[ -n "${MPV_LAUNCHER_WATCH_LATER_DIR:-}" ]]; then
    echo "${MPV_LAUNCHER_WATCH_LATER_DIR}"
    return
  fi
  if [[ -n "${XDG_CACHE_HOME:-}" ]]; then
    echo "${XDG_CACHE_HOME}/launcher/watch-later"
    return
  fi
  if [[ -n "${HOME:-}" ]]; then
    echo "${HOME}/.cache/launcher/watch-later"
    return
  fi
  echo "${TMPDIR:-/tmp}/launcher/watch-later"
}

launcher_root() {
  cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd
}

modernx_enabled() {
  local v="${MPV_LAUNCHER_MODERNX:-1}"
  [[ "$v" != "0" && "$v" != "false" && "$v" != "no" ]]
}

launcher_mpv_config_dir() {
  local root dir
  root="$(launcher_root)"
  if [[ -n "${MPV_LAUNCHER_CONFIG_DIR:-}" ]]; then
    echo "${MPV_LAUNCHER_CONFIG_DIR}"
    return 0
  fi
  dir="$root/misc/mpv"
  echo "$dir"
  return 0
}

modernx_script_path() {
  local root
  root="$(launcher_root)"
  echo "$root/misc/ModernX/modernx.lua"
}

# YouTube / --ytdl streaming defaults. Skipped when MPV_EXTRA_ARGS or MPV_NO_YOUTUBE_DEFAULTS=1.
# MPV_LAUNCHER_YOUTUBE_MAX_HEIGHT (default 1080; use 720 on weak TVs).
# MPV_LAUNCHER_YOUTUBE_PROGRESSIVE=1 — single-file stream (more stable, slightly lower quality).
youtube_max_height() {
  local v="${MPV_LAUNCHER_YOUTUBE_MAX_HEIGHT:-1080}"
  if [[ ! "$v" =~ ^[0-9]+$ ]] || [[ "$v" -lt 360 ]]; then
    v=1080
  fi
  if [[ "$v" -gt 2160 ]]; then
    v=2160
  fi
  echo "$v"
}

youtube_ytdl_format() {
  local max_h="$1"
  if [[ "${MPV_LAUNCHER_YOUTUBE_PROGRESSIVE:-}" == "1" ]]; then
    printf 'best[height<=%s]/best' "$max_h"
    return 0
  fi
  # Prefer H.264 DASH (hwdec-friendly), then any DASH, then one progressive file.
  printf 'bestvideo[height<=%s][vcodec^=avc1]+bestaudio/bestvideo[height<=%s]+bestaudio/best[height<=%s]/best' \
    "$max_h" "$max_h" "$max_h"
}

buffer_cache_secs() {
  local default_secs="$1"
  local v="${MPV_LAUNCHER_BUFFER_CACHE_SECS:-$default_secs}"
  if [[ ! "$v" =~ ^[0-9]+$ ]] || [[ "$v" -lt 1 ]]; then
    v="$default_secs"
  fi
  echo "$v"
}

youtube_mpv_extra_args() {
  if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
    return 1
  fi
  if [[ "${MPV_NO_YOUTUBE_DEFAULTS:-}" == "1" || "${MPV_YOUTUBE_DEFAULTS:-}" == "0" ]]; then
    return 1
  fi
  local max_h cache_secs
  max_h="$(youtube_max_height)"
  cache_secs="$(buffer_cache_secs 15)"
  echo "--ytdl-format=$(youtube_ytdl_format "$max_h")"
  ytdl_stream_buffer_args "$cache_secs"
  ytdl_network_retry_args
}

# Lighter cache defaults for other --ytdl pages (not direct media URLs).
ytdl_mpv_extra_args() {
  if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
    return 1
  fi
  local cache_secs
  cache_secs="$(buffer_cache_secs 10)"
  ytdl_stream_buffer_args "$cache_secs"
  ytdl_network_retry_args
}

ytdl_stream_buffer_args() {
  local cache_secs="${1:-10}"
  local readahead=10
  if [[ "$cache_secs" =~ ^[0-9]+$ ]] && [[ "$cache_secs" -lt "$readahead" ]]; then
    readahead="$cache_secs"
  fi
  echo '--cache=yes'
  echo "--cache-secs=${cache_secs}"
  echo '--cache-pause=yes'
  echo '--cache-pause-initial=yes'
  echo "--demuxer-readahead-secs=${readahead}"
  echo '--demuxer-max-bytes=96MiB'
  echo '--demuxer-max-back-bytes=48MiB'
  echo '--demuxer-thread=yes'
  echo '--stream-buffer-size=1MiB'
}

ytdl_network_retry_args() {
  echo '--ytdl-raw-options=retries=10,fragment-retries=10'
}

embedded_mpv_extra_args() {
  if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
    return 1
  fi
  if [[ "${MPV_NO_EMBEDDED_DEFAULTS:-}" == "1" ]]; then
    return 1
  fi
  if [[ "${MPV_EMBEDDED_DEFAULTS:-}" == "1" ]] && [[ "$(uname -s)" == "Linux" ]]; then
    echo "--vo=drm --hwdec=auto-safe"
    return 0
  fi
  if [[ "$(uname -s)" != "Linux" ]]; then
    return 1
  fi
  local arch
  arch="$(uname -m)"
  [[ "$arch" == "arm"* || "$arch" == "aarch64" ]] || return 1
  if [[ ! -r /proc/device-tree/compatible ]]; then
    return 1
  fi
  local compat
  compat="$(tr '\0' '\n' </proc/device-tree/compatible | tr '[:upper:]' '[:lower:]')"
  if [[ "$compat" == *rk3566* || "$compat" == *rk3568* ]]; then
    echo "--vo=drm --hwdec=auto-safe"
    return 0
  fi
  if [[ "$compat" == *radxa* && "$compat" == *rockchip* ]]; then
    echo "--vo=drm --hwdec=auto-safe"
    return 0
  fi
  return 1
}

osd_playing_message() {
  local template="${1:-Playing… %s}"
  local title="${2:-}"
  title="$(echo "$title" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  if [[ -z "$title" ]]; then
    title='${media-title}'
  fi
  if [[ "$template" == *%s* ]]; then
    printf '%s' "${template//%s/$title}"
  else
    printf '%s' "$template"
  fi
}

SEC="$(load_timeout_sec)"
if needs_ytdl_url "$URL" && [[ -z "${MPV_LAUNCHER_LOAD_TIMEOUT_SEC:-}" ]]; then
  SEC=30
fi
ARGS=(--fullscreen --keep-open=no)

if modernx_enabled; then
  # Force launcher mpv config by default so user/global mpv.conf doesn't shadow it.
  # Override: MPV_LAUNCHER_CONFIG_DIR=/path/to/mpv-config
  ARGS+=(--config-dir="$(launcher_mpv_config_dir)")

  # Ensure we don't get "two OSCs" (builtin osc + ModernX, or other scripts).
  # We'll explicitly load ModernX only.
  ARGS+=(--load-scripts=no --osc=no)

  # Also force-load ModernX explicitly. This avoids relying on mpv auto-loading
  # scripts from config-dir/scripts and makes "no UI change" impossible to miss.
  mx="$(modernx_script_path)"
  if [[ -f "$mx" ]]; then
    ARGS+=(--script="$mx")
  fi
fi

if [[ "${MPV_LAUNCHER_NO_IMMEDIATE_WINDOW:-}" != "1" ]]; then
  ARGS+=(--force-window=immediate)
fi

if stats_overlay_enabled; then
  ARGS+=(--load-stats-overlay=yes)
fi

if [[ "${MPV_LAUNCHER_OSD:-}" != "0" ]]; then
  ARGS+=(
    --osd-on-seek=msg-bar
    --osd-duration=2500
    --osd-fractions=yes
  )
fi

if [[ "$SEC" -gt 0 ]]; then
  ARGS+=(--network-timeout="$SEC")
fi

if needs_ytdl_url "$URL"; then
  if ! command -v yt-dlp >/dev/null 2>&1 && ! command -v youtube-dl >/dev/null 2>&1; then
    fail "Page playback requires yt-dlp. Run scripts/install-video.sh or scripts/install-all.sh."
  fi
  ARGS+=(--ytdl=yes)
  if is_youtube_url "$URL"; then
    while IFS= read -r yt_arg; do
      [[ -n "$yt_arg" ]] && ARGS+=("$yt_arg")
    done < <(youtube_mpv_extra_args 2>/dev/null || true)
  else
    while IFS= read -r yt_arg; do
      [[ -n "$yt_arg" ]] && ARGS+=("$yt_arg")
    done < <(ytdl_mpv_extra_args 2>/dev/null || true)
  fi
fi

if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
  # shellcheck disable=SC2206
  EXTRA=($MPV_EXTRA_ARGS)
  ARGS+=("${EXTRA[@]}")
else
  emb="$(embedded_mpv_extra_args || true)"
  if [[ -n "$emb" ]]; then
    # shellcheck disable=SC2206
    EMB=($emb)
    ARGS+=("${EMB[@]}")
  fi
fi

IPC_SOCK=""
if [[ "$(uname -s)" != "MINGW"* && "$(uname -s)" != "MSYS"* && "$(uname -s)" != "CYGWIN"* ]]; then
  need_ipc=0
  if [[ "$SEC" -gt 0 ]] && load_watchdog_enabled; then
    need_ipc=1
  fi
  if feedback_enabled; then
    need_ipc=1
  fi
  if [[ "$need_ipc" -eq 1 ]]; then
    IPC_SOCK="$(mktemp "${TMPDIR:-/tmp}/mpv-ipc.XXXXXX")"
    rm -f "$IPC_SOCK"
    ARGS+=(--input-ipc-server="$IPC_SOCK")
  fi
fi

cleanup() {
  [[ -n "${IPC_SOCK:-}" && -e "$IPC_SOCK" ]] && rm -f "$IPC_SOCK"
}
trap cleanup EXIT

if video_resume_enabled; then
  wl_dir="$(watch_later_directory)"
  mkdir -p "$wl_dir"
  ARGS+=(
    --watch-later-directory="$wl_dir"
    --save-position-on-quit
    --resume-playback=yes
  )
fi

ARGS+=("$URL")

# Debug: print final mpv argv so it's undeniable what we run.
if debug_enabled; then
  echo "LAUNCHER_STATUS: mpv argv:" >&2
  echo "LAUNCHER_STATUS: mpv ${ARGS[*]}" >&2
fi

mpv "${ARGS[@]}" </dev/null &
MPV_PID=$!

# mpv window should appear quickly (force-window=immediate). Hide launcher once started.
launcher_status hide

# Optional startup OSD (Playing…) — built after mpv fork so it does not delay launch.
if feedback_enabled && [[ -n "$IPC_SOCK" ]] && command -v python3 >/dev/null 2>&1; then
  template="Playing… %s"
  if [[ -n "${LAUNCHER_LANGS_DIR:-}" ]]; then
    lang="$(echo "${LAUNCHER_LANG:-en}" | tr '[:upper:]' '[:lower:]')"
    [[ "$lang" == ua ]] && lang=uk
    langfile="${LAUNCHER_LANGS_DIR}/${lang}.json"
    if [[ -f "$langfile" ]]; then
      template="$(python3 - "$langfile" <<'PY' 2>/dev/null || echo "Playing… %s"
import json, sys
with open(sys.argv[1], encoding="utf-8") as f:
    d = json.load(f)
print(d.get("mpv_osd_playing") or "Playing… %s")
PY
)"
    fi
  fi
  STARTUP_OSD="$(osd_playing_message "$template" "$TITLE")"
else
  STARTUP_OSD=""
fi

if [[ -n "$STARTUP_OSD" && -n "$IPC_SOCK" ]]; then
  python3 - "$IPC_SOCK" "$STARTUP_OSD" "$SEC" <<'PY' &
import json, socket, sys, time
sock_path, text, sec = sys.argv[1], sys.argv[2], int(sys.argv[3] or "10")
dur_ms = max(sec, 1) * 1000
for _ in range(60):
    try:
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(0.15)
        s.connect(sock_path)
        req = json.dumps({"request_id": 2, "command": ["show-text", text, dur_ms, 0]}) + "\n"
        s.sendall(req.encode())
        s.close()
        break
    except OSError:
        time.sleep(0.1)
PY
fi

wait_code=0
use_watchdog=0
if [[ "$SEC" -gt 0 && -n "$IPC_SOCK" ]] && load_watchdog_enabled && command -v python3 >/dev/null 2>&1; then
  use_watchdog=1
fi

if [[ "$use_watchdog" -eq 1 ]]; then
  if ! python3 - "$MPV_PID" "$IPC_SOCK" "$SEC" <<'PY'
import json, socket, subprocess, sys, time

pid = int(sys.argv[1])
sock_path = sys.argv[2]
sec = int(sys.argv[3])

def mpv_alive():
    try:
        subprocess.check_call(["kill", "-0", str(pid)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        return True
    except subprocess.CalledProcessError:
        return False

def ipc_time_pos():
    try:
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(0.12)
        s.connect(sock_path)
        req = json.dumps({"request_id": 1, "command": ["get_property", "time-pos"]}) + "\n"
        s.sendall(req.encode())
        s.settimeout(0.35)
        buf = b""
        while len(buf) < 65536:
            chunk = s.recv(4096)
            if not chunk:
                break
            buf += chunk
            if b"\n" in buf:
                break
        s.close()
        for line in buf.splitlines():
            msg = json.loads(line)
            if msg.get("request_id") == 1:
                return msg.get("error") == "success" and msg.get("data") is not None
    except (OSError, json.JSONDecodeError, ValueError):
        pass
    return False

deadline = time.time() + sec
ipc_ok = False
while mpv_alive():
    if ipc_time_pos():
        sys.exit(0)
    try:
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(0.05)
        s.connect(sock_path)
        s.close()
        ipc_ok = True
    except OSError:
        pass
    if time.time() >= deadline:
        if ipc_ok:
            subprocess.call(["kill", str(pid)])
            time.sleep(0.2)
        sys.exit(1 if ipc_ok else 0)
    time.sleep(0.2)
sys.exit(0)
PY
  then
    wait_code=1
    fail "The stream did not start within ${SEC} seconds."
  fi
fi

if ! wait "$MPV_PID"; then
  wait_code=1
  fail "Playback ended with an error."
fi

exit "$wait_code"
