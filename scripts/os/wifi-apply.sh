#!/usr/bin/env bash
# Connect to WiFi using WIFI_SSID and WIFI_PASSWORD from the environment.
# Source wifi.sh before calling this script (see docs/wifi-setup.md).
set -euo pipefail

SSID="${WIFI_SSID:-}"
PASS="${WIFI_PASSWORD:-}"

if [[ -z "$SSID" ]]; then
  echo "wifi-apply: WIFI_SSID not set" >&2
  exit 1
fi

if command -v nmcli >/dev/null 2>&1; then
  nmcli radio wifi on >/dev/null 2>&1 || true
  if nmcli -t -f NAME connection show 2>/dev/null | grep -Fxq "$SSID"; then
    nmcli connection up "$SSID"
  else
    if [[ -n "$PASS" ]]; then
      nmcli device wifi connect "$SSID" password "$PASS"
    else
      nmcli device wifi connect "$SSID"
    fi
  fi
  exit 0
fi

if command -v wpa_cli >/dev/null 2>&1; then
  IFACE="${WIFI_IFACE:-wlan0}"
  WPA_CONF="${WIFI_WPA_CONF:-/etc/wpa_supplicant/wpa_supplicant.conf}"
  mkdir -p "$(dirname "$WPA_CONF")"
  NET_ID=$(wpa_cli -i "$IFACE" add_network 2>/dev/null | tail -1)
  wpa_cli -i "$IFACE" set_network "$NET_ID" ssid "\"$SSID\""
  if [[ -n "$PASS" ]]; then
    wpa_cli -i "$IFACE" set_network "$NET_ID" psk "\"$PASS\""
  else
    wpa_cli -i "$IFACE" set_network "$NET_ID" key_mgmt NONE
  fi
  wpa_cli -i "$IFACE" enable_network "$NET_ID"
  wpa_cli -i "$IFACE" save_config
  exit 0
fi

echo "wifi-apply: need nmcli or wpa_cli" >&2
exit 1
