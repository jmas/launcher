#!/usr/bin/env bash
# curl, python3, jq — used by runners and remote menus.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=scripts/lib/common.sh
source "$ROOT/scripts/lib/common.sh"

note "Launcher utilities ($ROOT)"

install_utils

note "Utilities ready."
