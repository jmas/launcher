package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// setupModeFromEnv — LAUNCHER_SETUP_MODE=1 or presence of LAUNCHER_SETUP_FLAG file.
func setupModeFromEnv() bool {
	if envBoolTruthy("LAUNCHER_SETUP_MODE") {
		return true
	}
	flag := strings.TrimSpace(os.Getenv("LAUNCHER_SETUP_FLAG"))
	if flag == "" {
		return false
	}
	_, err := os.Stat(flag)
	return err == nil
}

// wifiConfigPath — LAUNCHER_WIFI_CONFIG or <LAUNCHER_ROOT>/wifi.sh.
func wifiConfigPath() string {
	if p := strings.TrimSpace(os.Getenv("LAUNCHER_WIFI_CONFIG")); p != "" {
		return p
	}
	if root := findProjectRoot(); root != "" {
		return filepath.Join(root, "wifi.sh")
	}
	return "wifi.sh"
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// writeWifiConfig writes shell exports for OS init scripts to source before WiFi connect.
func writeWifiConfig(ssid, password string) error {
	ssid = strings.TrimSpace(ssid)
	if ssid == "" {
		return fmt.Errorf("wifi: empty SSID")
	}
	path := wifiConfigPath()
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("wifi: mkdir %s: %w", dir, err)
		}
	}
	body := fmt.Sprintf(`# WiFi credentials — written by launcher setup mode. Do not commit (gitignored).
# Source before connecting:  set -a && source %s && set +a
export WIFI_SSID=%s
export WIFI_PASSWORD=%s
`, path, shellSingleQuote(ssid), shellSingleQuote(password))
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return fmt.Errorf("wifi: write %s: %w", path, err)
	}
	return nil
}
