#!/usr/bin/env bash
# Example boot helper for appliance images: apply saved WiFi or start launcher in setup mode.
# Adjust paths for your image (Buildroot, Raspberry Pi OS, etc.).
set -euo pipefail

ROOT="${LAUNCHER_ROOT:-/opt/launcher}"
WIFI_SH="${LAUNCHER_WIFI_CONFIG:-$ROOT/wifi.sh}"
BIN="${LAUNCHER_BIN:-$ROOT/launcher}"
RUN_SH="${LAUNCHER_RUN:-$ROOT/run.sh}"

cd "$ROOT"

# Load appliance .env if present
if [[ -f "$ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/.env"
  set +a
fi

# Apply saved credentials before checking connectivity
if [[ -f "$WIFI_SH" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$WIFI_SH"
  set +a
  if [[ -x "$ROOT/scripts/os/wifi-apply.sh" ]]; then
    "$ROOT/scripts/os/wifi-apply.sh" || true
  fi
fi

wifi_ok() {
  if command -v nmcli >/dev/null 2>&1; then
    nmcli -t -f CONNECTIVITY g 2>/dev/null | grep -q full && return 0
  fi
  ping -c1 -W2 8.8.8.8 >/dev/null 2>&1
}

if ! wifi_ok; then
  export LAUNCHER_SETUP_MODE=1
  # OS should start a setup hotspot and set the SSID the user must join on the phone:
  # export LAUNCHER_SETUP_AP_SSID="MyBox-Setup"
  echo "launcher-boot: no WiFi — starting setup mode" >&2
fi

SETUP=0
if [[ "${LAUNCHER_SETUP_MODE:-}" == "1" ]]; then
  SETUP=1
fi

if [[ -x "$RUN_SH" ]]; then
  "$RUN_SH"
else
  "$BIN" "${LAUNCHER_MENU:-content/menu.json}"
fi
EXIT=$?

# Setup mode saves wifi.sh and exits 0 — reboot so init can apply WiFi on next boot.
if [[ "$SETUP" -eq 1 ]] && [[ "$EXIT" -eq 0 ]] && [[ -f "$WIFI_SH" ]]; then
  echo "launcher-boot: WiFi provisioned, rebooting" >&2
  reboot
fi
exit "$EXIT"
