package main

import (
	"os"
	"path/filepath"
	"strings"
)

// findProjectRoot returns the repo root (content/, langs/, runners/) or "" if unknown.
func findProjectRoot() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_ROOT")); d != "" {
		return d
	}
	marks := []string{
		filepath.Join("content", "menu.json"),
		filepath.Join("langs", "en.json"),
		filepath.Join("runners", "video.sh"),
	}
	tryDir := func(dir string) (string, bool) {
		for _, m := range marks {
			if _, err := os.Stat(filepath.Join(dir, m)); err != nil {
				return "", false
			}
		}
		return dir, true
	}
	walk := func(start string, max int) (string, bool) {
		dir := start
		for i := 0; i < max; i++ {
			if root, ok := tryDir(dir); ok {
				return root, true
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
		return "", false
	}
	if wd, err := os.Getwd(); err == nil {
		if root, ok := walk(wd, 12); ok {
			return root
		}
	}
	if exe, err := os.Executable(); err == nil {
		if root, ok := walk(filepath.Dir(exe), 6); ok {
			return root
		}
	}
	return ""
}
