package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteWifiConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wifi.sh")
	t.Setenv("LAUNCHER_WIFI_CONFIG", path)

	if err := writeWifiConfig(`Cafe's WiFi`, `pass"word`); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `export WIFI_SSID='Cafe'\''s WiFi'`) {
		t.Fatalf("SSID quote: %q", s)
	}
	if !strings.Contains(s, `export WIFI_PASSWORD='pass"word'`) {
		t.Fatalf("password quote: %q", s)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %o", info.Mode().Perm())
	}
}

func TestWriteWifiConfigEmptySSID(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAUNCHER_WIFI_CONFIG", filepath.Join(dir, "wifi.sh"))
	if err := writeWifiConfig("  ", "x"); err == nil {
		t.Fatal("expected error for empty SSID")
	}
}

func TestSetupModeFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_SETUP_MODE", "")
	t.Setenv("LAUNCHER_SETUP_FLAG", "")
	if setupModeFromEnv() {
		t.Fatal("expected false")
	}
	t.Setenv("LAUNCHER_SETUP_MODE", "1")
	if !setupModeFromEnv() {
		t.Fatal("expected true from LAUNCHER_SETUP_MODE")
	}
	t.Setenv("LAUNCHER_SETUP_MODE", "")
	flag := filepath.Join(t.TempDir(), "setup.flag")
	if err := os.WriteFile(flag, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LAUNCHER_SETUP_FLAG", flag)
	if !setupModeFromEnv() {
		t.Fatal("expected true from flag file")
	}
}
