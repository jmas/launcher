#!/usr/bin/env bash
# Install everything needed to build and run the launcher.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

note() { echo "==> $*"; }

note "Installing all launcher dependencies in $ROOT"
note ""

for script in install-build-deps.sh install-utils.sh install-video.sh install-nes-emulator.sh; do
  note "--- $script ---"
  bash "$ROOT/scripts/$script"
  echo ""
done

chmod +x "$ROOT/runners/"*.sh 2>/dev/null || true
chmod +x "$ROOT/scripts/"*.sh 2>/dev/null || true

note "--- fetch-content.sh ---"
bash "$ROOT/scripts/fetch-content.sh"
echo ""

note "All install steps finished."
note "Build and run:"
note "  ./build.sh"
note "  ./run.sh"
note ""
note "Optional: ./scripts/check-deps.sh — verify installed tools"
