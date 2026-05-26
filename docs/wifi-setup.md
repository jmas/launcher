# WiFi setup mode

For devices shipped without WiFi credentials (Raspberry Pi, Buildroot, etc.), the launcher runs in **setup mode**: numbered on-screen steps (language-agnostic), a phone web UI, and shell config files the OS sources on boot.

## Flow

1. **OS** — No WiFi: start device **hotspot** (captive AP), set `LAUNCHER_SETUP_AP_SSID` to that network name, start launcher with `LAUNCHER_SETUP_MODE=1`.
2. **TV** — Step ① language (all `langs/*.json` locales) → saved to **`lang.sh`**.
3. **TV + phone** — Step ① join device Wi‑Fi (AP name on screen) → ② scan QR → ③ enter **home** Wi‑Fi on the phone.
4. **Launcher** — Writes **`wifi.sh`**, exits **0** → OS **reboots**.
5. **Next boot** — Source `lang.sh`, `wifi.sh`, run `wifi-apply.sh`, start normal menu.

## Launcher environment

| Variable | Purpose |
|----------|---------|
| `LAUNCHER_SETUP_MODE=1` | Setup mode (no menu JSON required) |
| `LAUNCHER_SETUP_FLAG` | Flag file path; if it exists, setup mode is on |
| `LAUNCHER_SETUP_AP_SSID` | Hotspot SSID from OS (shown on TV step ①) |
| `LAUNCHER_LANG_CONFIG` | Path for `lang.sh` (default `$LAUNCHER_ROOT/lang.sh`) |
| `LAUNCHER_WIFI_CONFIG` | Path for `wifi.sh` (default `$LAUNCHER_ROOT/wifi.sh`) |
| `LAUNCHER_REMOTE=1` | Web UI (default in `run.sh`) |
| `LAUNCHER_REMOTE_PIN` | Optional PIN before setup pages |

`./run.sh` loads `.env`, then **`lang.sh`**, then **`wifi.sh`**.

## Config files (gitignored)

| File | Written by | Contents |
|------|------------|----------|
| `lang.sh` | Language step | `export LAUNCHER_LANG='<code>'` (`code` = `langs/<code>.json`) |
| `wifi.sh` | WiFi form | `export WIFI_SSID=…`, `export WIFI_PASSWORD=…` |

Examples: `lang.sh.example`, `wifi.sh.example`.

Add a locale: create `langs/<code>.json` (copy `en.json`) and set **`locale_label`** to the native language name (shown on the setup screen). English is listed first when present.

## OS hotspot example

```bash
# After starting hostapd / NetworkManager hotspot:
export LAUNCHER_SETUP_AP_SSID="MyBox-Setup"
export LAUNCHER_SETUP_MODE=1
/opt/launcher/run.sh
```

## Example OS integration

See `scripts/os/`:

- **`launcher-boot.sh`** — Apply `wifi.sh`, detect connectivity, setup vs menu, reboot after provisioning.
- **`wifi-apply.sh`** — Connect via `nmcli` or `wpa_cli`.

## Testing locally

```bash
rm -f lang.sh wifi.sh
LAUNCHER_SETUP_MODE=1 \
LAUNCHER_SETUP_AP_SSID="Launcher-Test" \
LAUNCHER_WINDOWED=1 \
./run.sh
```

## Security

- `lang.sh` / `wifi.sh` are mode `0600` and gitignored.
- Use `LAUNCHER_REMOTE_PIN` on production images.
