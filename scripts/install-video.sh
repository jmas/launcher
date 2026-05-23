#!/usr/bin/env bash
# mpv + yt-dlp for runners/video.sh (including YouTube examples).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=scripts/lib/common.sh
source "$ROOT/scripts/lib/common.sh"

note "Video playback dependencies ($ROOT)"

install_mpv
install_yt_dlp

if has_cmd mpv; then
  note "mpv OK: $(command -v mpv)"
else
  warn "mpv not found after install"
fi
if has_cmd yt-dlp || has_cmd youtube-dl; then
  note "YouTube helper OK: $(command -v yt-dlp 2>/dev/null || command -v youtube-dl)"
else
  warn "yt-dlp not found — YouTube menu items will fail until it is installed"
fi

note "Video deps ready."
