package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func downloadCacheDir() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_CACHE_DIR")); d != "" {
		return d
	}
	if home, err := os.UserCacheDir(); err == nil && home != "" {
		return filepath.Join(home, "fast-ui-launcher", "resources")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "cache", "resources")
	}
	return filepath.Join(os.TempDir(), "fast-ui-launcher-cache", "resources")
}

func cacheFileNameForURL(rawURL string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(rawURL)))
	return hex.EncodeToString(sum[:]) + tempSuffixForURL(rawURL, ".bin")
}

func cachedResourcePath(rawURL string) (string, error) {
	dir := downloadCacheDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, cacheFileNameForURL(rawURL)), nil
}

func resourceCacheHit(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Size() > 0
}

func installDownloadToCache(partPath, cachePath string) error {
	if err := os.Rename(partPath, cachePath); err == nil {
		return nil
	}
	if err := copyFile(partPath, cachePath); err != nil {
		_ = os.Remove(partPath)
		return err
	}
	_ = os.Remove(partPath)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

func formatCacheReadyMessage(ui uiStrings) string {
	return pickString(ui.CacheReady, "Ready (cached)")
}
