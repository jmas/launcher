#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

BIN="${BIN:-launcher}"

if ! command -v go >/dev/null 2>&1; then
  echo "build.sh: go not found in PATH" >&2
  exit 1
fi

export CGO_ENABLED=1
go build -o "$BIN" ./src

chmod +x "$ROOT/runners/"*.sh 2>/dev/null || true

echo "built $ROOT/$BIN"
