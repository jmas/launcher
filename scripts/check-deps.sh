#!/usr/bin/env bash
# Verify external tools required by the launcher (no installs).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=scripts/lib/common.sh
source "$ROOT/scripts/lib/common.sh"

ok=0
warn_count=0
fail=0

check() {
  local level="$1" label="$2" cmd="$3"
  if has_cmd "$cmd"; then
    echo "  OK   $label ($cmd)"
    return 0
  fi
  case "$level" in
    required)
      echo "  FAIL $label — missing: $cmd" >&2
      fail=$((fail + 1))
      ;;
    recommended)
      echo "  WARN $label — missing: $cmd (recommended)" >&2
      warn_count=$((warn_count + 1))
      ;;
    optional)
      echo "  skip $label — optional: $cmd"
      ;;
  esac
}

echo "Launcher dependency check ($ROOT)"
echo ""

echo "Build (./build.sh):"
if go_version_ok; then
  echo "  OK   Go $(go version | sed 's/go version //')"
  ok=$((ok + 1))
else
  if has_cmd go; then
    echo "  WARN Go too old: $(go version)" >&2
    warn_count=$((warn_count + 1))
  else
    echo "  FAIL Go not installed" >&2
    fail=$((fail + 1))
  fi
fi
case "$(os_name)" in
  Darwin)
    if xcode-select -p >/dev/null 2>&1; then
      echo "  OK   Xcode Command Line Tools"
    else
      echo "  FAIL Xcode CLT not installed (needed for CGO)" >&2
      fail=$((fail + 1))
    fi
    ;;
  Linux)
  echo "  info gcc/pkg-config/OpenGL libs — run scripts/install-build-deps.sh if build fails"
  ;;
esac
echo ""

echo "Launcher binary:"
if [[ -x "$ROOT/launcher" ]] || [[ -x "$ROOT/${BIN:-launcher}" ]]; then
  echo "  OK   launcher binary present"
else
  echo "  WARN launcher not built yet — run ./build.sh" >&2
  warn_count=$((warn_count + 1))
fi
echo ""

echo "Runners (video):"
check required mpv mpv
check recommended "YouTube (yt-dlp)" yt-dlp
check optional "YouTube (legacy)" youtube-dl
echo ""

echo "Runners (shared JSON / downloads):"
check recommended python3 python3
check optional jq jq
check recommended curl curl
check optional wget wget
echo ""

echo "Runners (NES):"
if [[ -x "/Applications/RetroArch.app/Contents/MacOS/RetroArch" ]] || has_cmd retroarch; then
  echo "  OK   RetroArch"
elif has_cmd fceux; then
  echo "  OK   fceux (fallback)"
else
  echo "  WARN No NES emulator — run scripts/install-nes-emulator.sh" >&2
  warn_count=$((warn_count + 1))
fi
echo ""

echo "Summary:"
if [[ "$fail" -eq 0 ]]; then
  echo "  Required tools: OK"
else
  echo "  Required tools missing: $fail"
fi
if [[ "$warn_count" -gt 0 ]]; then
  echo "  Warnings: $warn_count (some features may be limited)"
fi
echo ""
echo "Install everything: ./scripts/install-all.sh"

if [[ "$fail" -gt 0 ]]; then
  exit 1
fi
