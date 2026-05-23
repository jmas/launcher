#!/usr/bin/env bash
# Build toolchain for ./build.sh (Go + CGO / raylib-go).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=scripts/lib/common.sh
source "$ROOT/scripts/lib/common.sh"

note "Launcher build dependencies ($ROOT)"

install_build_deps

note "Build deps ready. Next: ./build.sh"
