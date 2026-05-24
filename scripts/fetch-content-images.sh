#!/usr/bin/env bash
# Download menu icons and backgrounds into content/images/ (see content/images/README.txt).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ICON_DIR="$ROOT/content/images/icons"
BG_DIR="$ROOT/content/images/backgrounds"
mkdir -p "$ICON_DIR" "$BG_DIR"

fetch() {
  local out="$1"
  local url="$2"
  sleep 0.4
  if curl -fsSL --retry 3 --retry-delay 2 --connect-timeout 20 -o "$out" "$url"; then
    echo "  ok $out"
  else
    echo "  FAIL $out <- $url" >&2
    return 1
  fi
}

LOFI_GIRL_LOGO="https://upload.wikimedia.org/wikipedia/commons/thumb/0/0f/Lofi_Girl_logo_%282024%29.svg/500px-Lofi_Girl_logo_%282024%29.svg.png"

yt_thumb() {
  local id="$1"
  echo "https://i.ytimg.com/vi/${id}/hqdefault.jpg"
}

# fetch_yt_icon — YouTube hqdefault is 4:3; center-crop to square for menu thumbs.
fetch_yt_icon() {
  local out="$1"
  local id="$2"
  local url
  url="$(yt_thumb "$id")"
  if command -v ffmpeg >/dev/null; then
    sleep 0.4
    local tmp
    tmp="$(mktemp "${TMPDIR:-/tmp}/yt-thumb.XXXXXX")"
    if curl -fsSL --retry 3 --retry-delay 2 --connect-timeout 20 -o "$tmp" "$url" \
      && ffmpeg -loglevel error -y -i "$tmp" \
        -vf "scale=330:330:force_original_aspect_ratio=increase,crop=330:330" -q:v 3 "$out"; then
      rm -f "$tmp"
      echo "  ok $out (YouTube thumb, square)"
      return 0
    fi
    rm -f "$tmp"
  fi
  fetch "$out" "$url"
}

echo "Fetching content images…"

# --- Backgrounds (wide) ---
fetch "$BG_DIR/menu-root.jpg" "https://peach.blender.org/wp-content/uploads/bbb-splash.png"
# NES games menu background (bundled; see content/images/sources/)
NES_BG_SRC="$ROOT/content/images/sources/nes-menu-background.jpg"
if [[ ! -f "$NES_BG_SRC" ]]; then
  echo "  FAIL missing $NES_BG_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$NES_BG_SRC" -vf "scale=1280:-1" -q:v 3 "$BG_DIR/nes-menu.jpg"; then
    echo "  ok $BG_DIR/nes-menu.jpg (NES menu background)"
  else
    echo "  FAIL $BG_DIR/nes-menu.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$NES_BG_SRC" "$BG_DIR/nes-menu.jpg"
  echo "  ok $BG_DIR/nes-menu.jpg (NES menu background)"
fi
fetch "$BG_DIR/youtube-menu.jpg" "$(yt_thumb 7NOSDKb0HlU)"
fetch "$BG_DIR/menu-sub.jpg" "https://peach.blender.org/wp-content/uploads/title_anouncement.jpg"

# --- Menu icons ---
fetch "$ICON_DIR/menu-root.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/330px-Big_buck_bunny_poster_big.jpg"
fetch "$ICON_DIR/nes-menu.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/8/82/NES-Console-Set.jpg/330px-NES-Console-Set.jpg"
fetch "$ICON_DIR/youtube-menu.jpg" "$(yt_thumb 7NOSDKb0HlU)"
fetch "$ICON_DIR/menu-sub.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/330px-Big_buck_bunny_poster_big.jpg"
fetch "$ICON_DIR/back.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/3/3f/Placeholder_view_vector.svg/330px-Placeholder_view_vector.svg.png"

# --- NES games ---
# Flappy Paratroopa title screen (bundled; see content/images/sources/)
FLAPPY_ICON_SRC="$ROOT/content/images/sources/flappy-paratroopa-title.png"
if [[ ! -f "$FLAPPY_ICON_SRC" ]]; then
  echo "  FAIL missing $FLAPPY_ICON_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$FLAPPY_ICON_SRC" -vf "scale=330:-1" -q:v 3 "$ICON_DIR/mario.jpg"; then
    echo "  ok $ICON_DIR/mario.jpg (Flappy Paratroopa title screen)"
  else
    echo "  FAIL $ICON_DIR/mario.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$FLAPPY_ICON_SRC" "$ICON_DIR/mario.jpg"
  echo "  ok $ICON_DIR/mario.jpg (Flappy Paratroopa title screen)"
fi
# Nova the Squirrel gameplay screenshot (bundled; see content/images/sources/)
NOVA_ICON_SRC="$ROOT/content/images/sources/nova-the-squirrel-screenshot.png"
if [[ ! -f "$NOVA_ICON_SRC" ]]; then
  echo "  FAIL missing $NOVA_ICON_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$NOVA_ICON_SRC" -vf "scale=330:-1" -q:v 3 "$ICON_DIR/nova.jpg"; then
    echo "  ok $ICON_DIR/nova.jpg (Nova the Squirrel screenshot)"
  else
    echo "  FAIL $ICON_DIR/nova.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$NOVA_ICON_SRC" "$ICON_DIR/nova.jpg"
  echo "  ok $ICON_DIR/nova.jpg (Nova the Squirrel screenshot)"
fi
fetch "$ICON_DIR/bobl.jpg" "https://img.itch.zone/aW1nLzQ1NjYyMDQucG5n/original/ctUUyN.png"
# Micro Mages gameplay screenshot (bundled; see content/images/sources/)
MICRO_MAGES_ICON_SRC="$ROOT/content/images/sources/micro-mages-screenshot.png"
if [[ ! -f "$MICRO_MAGES_ICON_SRC" ]]; then
  echo "  FAIL missing $MICRO_MAGES_ICON_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$MICRO_MAGES_ICON_SRC" -vf "scale=330:-1" -q:v 3 "$ICON_DIR/micro-mages.jpg"; then
    echo "  ok $ICON_DIR/micro-mages.jpg (Micro Mages screenshot)"
  else
    echo "  FAIL $ICON_DIR/micro-mages.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$MICRO_MAGES_ICON_SRC" "$ICON_DIR/micro-mages.jpg"
  echo "  ok $ICON_DIR/micro-mages.jpg (Micro Mages screenshot)"
fi
# Super Tilt Bro versus screen (bundled; see content/images/sources/)
SUPER_TILT_BRO_ICON_SRC="$ROOT/content/images/sources/super-tilt-bro-versus.png"
if [[ ! -f "$SUPER_TILT_BRO_ICON_SRC" ]]; then
  echo "  FAIL missing $SUPER_TILT_BRO_ICON_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$SUPER_TILT_BRO_ICON_SRC" -vf "scale=330:-1" -q:v 3 "$ICON_DIR/super-tilt-bro.jpg"; then
    echo "  ok $ICON_DIR/super-tilt-bro.jpg (Super Tilt Bro versus screen)"
  else
    echo "  FAIL $ICON_DIR/super-tilt-bro.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$SUPER_TILT_BRO_ICON_SRC" "$ICON_DIR/super-tilt-bro.jpg"
  echo "  ok $ICON_DIR/super-tilt-bro.jpg (Super Tilt Bro versus screen)"
fi
# Famidash Huge Man gameplay screenshot (bundled; see content/images/sources/)
FAMIDASH_HUGE_MAN_ICON_SRC="$ROOT/content/images/sources/famidash-huge-man-screenshot.png"
if [[ ! -f "$FAMIDASH_HUGE_MAN_ICON_SRC" ]]; then
  echo "  FAIL missing $FAMIDASH_HUGE_MAN_ICON_SRC" >&2
  exit 1
fi
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "$FAMIDASH_HUGE_MAN_ICON_SRC" -vf "scale=330:-1" -q:v 3 "$ICON_DIR/famidash-huge-man.jpg"; then
    echo "  ok $ICON_DIR/famidash-huge-man.jpg (Famidash Huge Man screenshot)"
  else
    echo "  FAIL $ICON_DIR/famidash-huge-man.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  cp "$FAMIDASH_HUGE_MAN_ICON_SRC" "$ICON_DIR/famidash-huge-man.jpg"
  echo "  ok $ICON_DIR/famidash-huge-man.jpg (Famidash Huge Man screenshot)"
fi
fetch "$ICON_DIR/jeznes.jpg" "https://repository-images.githubusercontent.com/625626106/fc5afae9-8412-4b62-86cf-20362f41dbba"
fetch "$ICON_DIR/snake.jpg" "https://raw.githubusercontent.com/sebastiandine/openNES-Snake/master/snake-screenhost-1.png"

# --- Sample videos ---
fetch "$ICON_DIR/big-buck-bunny.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/330px-Big_buck_bunny_poster_big.jpg"
if command -v ffmpeg >/dev/null; then
  sleep 0.4
  if ffmpeg -loglevel error -y -i "https://test-videos.co.uk/vids/jellyfish/mp4/h264/720/Jellyfish_720_10s_1MB.mp4" \
    -frames:v 1 -update 1 "$ICON_DIR/jellyfish.jpg"; then
    echo "  ok $ICON_DIR/jellyfish.jpg (ffmpeg frame)"
  else
    echo "  FAIL $ICON_DIR/jellyfish.jpg (ffmpeg)" >&2
    exit 1
  fi
else
  fetch "$ICON_DIR/jellyfish.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/5/5e/Compass_jellyfish%2C_Chrysaora_hysoscella.jpg/330px-Compass_jellyfish%2C_Chrysaora_hysoscella.jpg"
fi
fetch "$ICON_DIR/tears-of-steel.jpg" "$(yt_thumb R6MlUcmOul8)"
fetch "$ICON_DIR/sample-4k.jpg" "$(yt_thumb LXb3EKWsInQ)"
fetch "$ICON_DIR/mux-hls.jpg" "https://cdn.sanity.io/images/2ejqxsnu/production/3c30990cd139d5fcc986e9619639f73ea839f81e-600x103.png?auto=format&fit=max&w=600"
fetch "$ICON_DIR/apple-bipbop.jpg" "https://www.apple.com/ac/structured-data/images/knowledge_graph_logo.png"
fetch "$ICON_DIR/nashnet.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/3/3f/Placeholder_view_vector.svg/330px-Placeholder_view_vector.svg.png"

# --- YouTube (thumbnails match video URLs in descriptors) ---
fetch_yt_icon "$ICON_DIR/cs50-2024.jpg" "cwtpLIWylAw"
fetch_yt_icon "$ICON_DIR/fullstack-2025.jpg" "LzMnsfqjzkA"
fetch_yt_icon "$ICON_DIR/python-mosh.jpg" "K5KVEU3aaeQ"
fetch_yt_icon "$ICON_DIR/theo-react-t3.jpg" "d5x0JCZbAJs"
fetch_yt_icon "$ICON_DIR/spring-boot-2025.jpg" "GAgelbsTb9M"
fetch_yt_icon "$ICON_DIR/fireship-expo.jpg" "vFW_TxKLyrE"
fetch_yt_icon "$ICON_DIR/chillhop-radio.jpg" "7NOSDKb0HlU"
fetch "$ICON_DIR/lofi-girl-radio.jpg" "$LOFI_GIRL_LOGO"
fetch_yt_icon "$ICON_DIR/lofi-best-2024.jpg" "lA9FONoiuFA"
fetch_yt_icon "$ICON_DIR/chillhop-in-the-zone.jpg" "9M4jZuqdw04"
fetch_yt_icon "$ICON_DIR/lofi-cinematic-4h.jpg" "FuCrTDiYRj0"
fetch_yt_icon "$ICON_DIR/lofi-1am-study.jpg" "lTRiuFIWV54"

echo "Done. Icons: $(ls -1 "$ICON_DIR" | wc -l | tr -d ' ') files, backgrounds: $(ls -1 "$BG_DIR" | wc -l | tr -d ' ') files."
