#!/usr/bin/env bash
# Plays a type:"audio" descriptor JSON via mpv with a visible playlist UI.
# Invoked by the launcher as:
#   runners/audio.sh /absolute/or/relative/path/to/descriptor.json
#
# Descriptor formats:
# - single item:
#     { "type": "audio", "url": "music/song.mp3", "title": "Song" }
# - playlist:
#     { "type": "audio", "items": [ "a.mp3", {"url":"b.mp3","title":"B"}, "https://…/c.ogg" ] }
#
# Notes:
# - For remote descriptors, the launcher rewrites relative paths in "url" and "items[].url/items[]"
#   to absolute URLs before invoking this script.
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
  msg="$(lang_string "runner_audio_failed" "Audio runner failed")"
  if [[ -n "$cmd" ]]; then
    fail "${msg} (rc=${rc}, line ${LINENO}): ${cmd}"
  else
    fail "${msg} (rc=${rc}, line ${LINENO})."
  fi
' ERR

# BSD/macOS mktemp only substitutes trailing XXXXXX (not *.suffix in the template).
launcher_mktemp() {
  local suffix="${1:-}" base path
  base="$(mktemp "${TMPDIR:-/tmp}/launcher-audio.XXXXXX")"
  if [[ -n "$suffix" ]]; then
    path="${base}${suffix}"
    mv "$base" "$path"
    echo "$path"
  else
    echo "$base"
  fi
}

DESC="${1:?usage: audio.sh <descriptor.json>}"

if ! command -v mpv >/dev/null 2>&1; then
  fail "mpv is not installed. Run scripts/install-video.sh or scripts/install-all.sh."
fi

launcher_status "$(lang_string "runner_audio_starting" "Starting audio…")"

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
print(v if isinstance(v, str) else json.dumps(v, ensure_ascii=False))
PY
    return
  fi
  if command -v jq >/dev/null 2>&1; then
    jq -c --arg k "$key" '.[$k] // ""' "$file"
    return
  fi
  fail "Cannot read the audio file (install python3 or jq)."
}

TYPE="$(json_field "$DESC" type | tr '[:upper:]' '[:lower:]' | tr -d '[:space:]' | tr -d '"')"
if [[ "$TYPE" != "audio" ]]; then
  fail "This file is not a valid audio descriptor."
fi

TITLE_RAW="$(json_field "$DESC" title 2>/dev/null || true)"
TITLE="$(echo "$TITLE_RAW" | tr -d '\r' | sed 's/^"//;s/"$//')"

ITEMS_JSON="$(json_field "$DESC" items 2>/dev/null || echo "")"
URL_RAW="$(json_field "$DESC" url 2>/dev/null || echo "")"
URL="$(echo "$URL_RAW" | tr -d '\r' | sed 's/^"//;s/"$//')"

debug_enabled() {
  [[ "${MPV_LAUNCHER_DEBUG:-}" == "1" ]]
}

modernx_enabled() {
  local v="${MPV_LAUNCHER_MODERNX:-1}"
  [[ "$v" != "0" && "$v" != "false" && "$v" != "no" ]]
}

launcher_root() {
  cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd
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

playlist_overlay_enabled() {
  [[ "${MPV_LAUNCHER_PLAYLIST_OVERLAY:-1}" != "0" ]]
}

ipc_sock_make() {
  local s
  s="$(mktemp "${TMPDIR:-/tmp}/mpv-ipc.XXXXXX")"
  rm -f "$s"
  echo "$s"
}

TEMP_PLAYLIST=""
IPC_SOCK=""

cleanup() {
  trap - ERR
  set +e
  [[ -n "${TEMP_PLAYLIST:-}" && -f "$TEMP_PLAYLIST" ]] && rm -f "$TEMP_PLAYLIST"
  [[ -n "${IPC_SOCK:-}" && -e "$IPC_SOCK" ]] && rm -f "$IPC_SOCK"
}
trap cleanup EXIT

write_m3u_playlist() {
  local out="$1"
  # items can be: array of strings OR array of objects {url,title}
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$DESC" "$out" <<'PY'
import json, sys
desc_path, out_path = sys.argv[1], sys.argv[2]
with open(desc_path, encoding="utf-8") as f:
    d = json.load(f)
items = d.get("items")
if not isinstance(items, list) or not items:
    raise SystemExit(2)

def norm_item(it):
    if isinstance(it, str):
        return {"url": it.strip(), "title": ""}
    if isinstance(it, dict):
        u = str(it.get("url","")).strip()
        t = it.get("title")
        t = str(t).strip() if isinstance(t, str) else ""
        return {"url": u, "title": t}
    return {"url": "", "title": ""}

out = ["#EXTM3U"]
for it in items:
    it = norm_item(it)
    u = it["url"]
    if not u:
        continue
    t = it["title"]
    if t:
        out.append(f"#EXTINF:-1,{t}")
    out.append(u)

if len(out) <= 1:
    raise SystemExit(2)

with open(out_path, "w", encoding="utf-8") as f:
    f.write("\n".join(out) + "\n")
PY
    return $?
  fi
  if command -v jq >/dev/null 2>&1; then
    jq -r '
      if (.items|type) != "array" or (.items|length)==0 then
        empty
      else
        "#EXTM3U",
        (.items[] |
          if type=="string" then
            ( . | tostring )
          elif type=="object" and (.url|type)=="string" and (.url|length)>0 then
            (if (.title|type)=="string" and (.title|length)>0 then "#EXTINF:-1," + .title else empty end),
            (.url|tostring)
          else
            empty
          end
        )
      end
    ' "$DESC" >"$out"
    [[ -s "$out" ]] || return 2
    return 0
  fi
  fail "Cannot read playlist items (install python3 or jq)."
}

mpv_extra_args() {
  if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
    # shellcheck disable=SC2206
    EXTRA=($MPV_EXTRA_ARGS)
    printf '%s\0' "${EXTRA[@]}"
  fi
}

ARGS=(
  --fullscreen
  --force-window=immediate
  --keep-open=no
)

if modernx_enabled; then
  ARGS+=(--config-dir="$(launcher_mpv_config_dir)")
  ARGS+=(--load-scripts=no --osc=no)
  mx="$(modernx_script_path)"
  if [[ -f "$mx" ]]; then
    ARGS+=(--script="$mx")
  fi
  # Keep OSC visible for audio (playlist controls are on the OSC).
  # script-opts override misc/mpv/script-opts/osc.conf.
  ARGS+=(--script-opts=osc-visibility=always,osc-hidetimeout=-1,osc-showonpause=yes)
fi

need_ipc=0
if playlist_overlay_enabled; then
  need_ipc=1
fi
if [[ "$need_ipc" -eq 1 ]]; then
  IPC_SOCK="$(ipc_sock_make)"
  ARGS+=(--input-ipc-server="$IPC_SOCK")
fi

if [[ -n "${MPV_EXTRA_ARGS:-}" ]]; then
  # shellcheck disable=SC2206
  EXTRA=($MPV_EXTRA_ARGS)
  ARGS+=("${EXTRA[@]}")
fi

if [[ -n "${ITEMS_JSON:-}" && "${ITEMS_JSON:-}" != "\"\"" && "${ITEMS_JSON:-}" != "null" ]]; then
  TEMP_PLAYLIST="$(launcher_mktemp ".m3u8")"
  if ! write_m3u_playlist "$TEMP_PLAYLIST"; then
    fail "This audio descriptor has an empty playlist (items)."
  fi
  ARGS+=(--playlist="$TEMP_PLAYLIST")
elif [[ -n "${URL:-}" ]]; then
  ARGS+=("$URL")
else
  fail "This audio item has no playback address (url) and no playlist (items)."
fi

if debug_enabled; then
  echo "LAUNCHER_STATUS: mpv argv:" >&2
  echo "LAUNCHER_STATUS: mpv ${ARGS[*]}" >&2
fi

mpv "${ARGS[@]}" </dev/null &
MPV_PID=$!

launcher_status hide

# Show a long-lived playlist overlay (ModernX script message) so the user immediately sees the queue.
if playlist_overlay_enabled && [[ -n "$IPC_SOCK" ]] && command -v python3 >/dev/null 2>&1; then
  python3 - "$IPC_SOCK" <<'PY' &
import json, socket, time, sys
sock_path = sys.argv[1]
dur = "3600"  # seconds; ModernX treats it as duration parameter
for _ in range(80):
    try:
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(0.15)
        s.connect(sock_path)
        req = json.dumps({"request_id": 3, "command": ["script-message", "osc-playlist", dur]}) + "\n"
        s.sendall(req.encode())
        s.close()
        break
    except OSError:
        time.sleep(0.08)
PY
fi

wait_code=0
if ! wait "$MPV_PID"; then
  wait_code=1
  fail "Playback ended with an error."
fi

exit "$wait_code"

