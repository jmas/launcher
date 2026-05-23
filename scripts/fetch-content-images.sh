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

echo "Fetching content images…"

# --- Backgrounds (wide) ---
fetch "$BG_DIR/menu-root.jpg" "https://peach.blender.org/wp-content/uploads/bbb-splash.png"
fetch "$BG_DIR/nes-menu.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/8/82/NES-Console-Set.jpg/1280px-NES-Console-Set.jpg"
fetch "$BG_DIR/youtube-menu.jpg" "$(yt_thumb 7NOSDKb0HlU)"
fetch "$BG_DIR/menu-sub.jpg" "https://peach.blender.org/wp-content/uploads/title_anouncement.jpg"

# --- Menu / navigation icons ---
fetch "$ICON_DIR/menu-root.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/330px-Big_buck_bunny_poster_big.jpg"
fetch "$ICON_DIR/nes-menu.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/8/82/NES-Console-Set.jpg/330px-NES-Console-Set.jpg"
fetch "$ICON_DIR/youtube-menu.jpg" "$(yt_thumb 7NOSDKb0HlU)"
fetch "$ICON_DIR/menu-sub.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Big_buck_bunny_poster_big.jpg/330px-Big_buck_bunny_poster_big.jpg"
fetch "$ICON_DIR/back.jpg" "https://upload.wikimedia.org/wikipedia/commons/thumb/3/3f/Placeholder_view_vector.svg/330px-Placeholder_view_vector.svg.png"

# --- NES games ---
fetch "$ICON_DIR/mario.jpg" "https://opengraph.githubassets.com/462af9e5c8ef4529857eee3bbe088dca51a14fad1177cc25efc954d6792ad132/captain-http/flappy-paratroopa-nes"
fetch "$ICON_DIR/nova.jpg" "https://raw.githubusercontent.com/NovaSquirrel/NovaTheSquirrel/master/tools/title/title.png"
fetch "$ICON_DIR/bobl.jpg" "https://img.itch.zone/aW1nLzQ1NjYyMDQucG5n/original/ctUUyN.png"
fetch "$ICON_DIR/micro-mages.jpg" "https://img.itch.zone/aW1nLzIwNjY4MjEucG5n/original/UODmj4.png"
fetch "$ICON_DIR/roborun.jpg" "https://raw.githubusercontent.com/jones-hm/roborun-nes/main/res/game_level_1.png"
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
fetch "$ICON_DIR/cs50-2024.jpg" "$(yt_thumb cwtpLIWylAw)"
fetch "$ICON_DIR/fullstack-2025.jpg" "$(yt_thumb LzMnsfqjzkA)"
fetch "$ICON_DIR/python-mosh.jpg" "$(yt_thumb K5KVEU3aaeQ)"
fetch "$ICON_DIR/theo-react-t3.jpg" "$(yt_thumb d5x0JCZbAJs)"
fetch "$ICON_DIR/spring-boot-2025.jpg" "$(yt_thumb GAgelbsTb9M)"
fetch "$ICON_DIR/fireship-expo.jpg" "$(yt_thumb vFW_TxKLyrE)"
fetch "$ICON_DIR/chillhop-radio.jpg" "$(yt_thumb 7NOSDKb0HlU)"
fetch "$ICON_DIR/lofi-girl-radio.jpg" "$LOFI_GIRL_LOGO"
fetch "$ICON_DIR/lofi-best-2024.jpg" "$(yt_thumb lA9FONoiuFA)"
fetch "$ICON_DIR/chillhop-in-the-zone.jpg" "$(yt_thumb 9M4jZuqdw04)"
fetch "$ICON_DIR/lofi-cinematic-4h.jpg" "$(yt_thumb FuCrTDiYRj0)"
fetch "$ICON_DIR/lofi-1am-study.jpg" "$(yt_thumb lTRiuFIWV54)"

echo "Done. Icons: $(ls -1 "$ICON_DIR" | wc -l | tr -d ' ') files, backgrounds: $(ls -1 "$BG_DIR" | wc -l | tr -d ' ') files."
