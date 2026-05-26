package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// langConfigPath — LAUNCHER_LANG_CONFIG or <LAUNCHER_ROOT>/lang.sh.
func langConfigPath() string {
	if p := strings.TrimSpace(os.Getenv("LAUNCHER_LANG_CONFIG")); p != "" {
		return p
	}
	if root := findProjectRoot(); root != "" {
		return filepath.Join(root, "lang.sh")
	}
	return "lang.sh"
}

func langConfigExists() bool {
	path := langConfigPath()
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), "LAUNCHER_LANG=")
}

// readLangConfig returns uk|en from lang.sh, or "" if not provisioned.
func readLangConfig() string {
	path := langConfigPath()
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "export LAUNCHER_LANG=") {
			continue
		}
		v := strings.TrimPrefix(line, "export LAUNCHER_LANG=")
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		return normalizeLang(v)
	}
	return ""
}

// writeLangConfig saves LAUNCHER_LANG for run.sh and next boot (any langs/<code>.json).
func writeLangConfig(lang string) error {
	code, ok := canonicalLangCode(lang)
	if !ok {
		return fmt.Errorf("lang: unsupported %q", lang)
	}
	lang = code
	path := langConfigPath()
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("lang: mkdir %s: %w", dir, err)
		}
	}
	body := fmt.Sprintf(`# Language — written by launcher setup mode. Do not commit (gitignored).
# Source on boot:  set -a && source %s && set +a
export LAUNCHER_LANG=%s
`, path, shellSingleQuote(lang))
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return fmt.Errorf("lang: write %s: %w", path, err)
	}
	_ = os.Setenv("LAUNCHER_LANG", lang)
	return nil
}

// setupAPSSIDFromEnv — hotspot SSID created by OS for phone connection (LAUNCHER_SETUP_AP_SSID).
func setupAPSSIDFromEnv() string {
	return strings.TrimSpace(os.Getenv("LAUNCHER_SETUP_AP_SSID"))
}
