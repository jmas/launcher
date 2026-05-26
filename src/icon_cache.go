package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// iconCacheDir — підготовлені миниатюри меню (resize + rounded corners) для швидкого повторного завантаження.
func iconCacheDir() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_ICON_CACHE_DIR")); d != "" {
		return d
	}
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_CACHE_DIR")); d != "" {
		return filepath.Join(d, "menu-icons")
	}
	if home, err := os.UserCacheDir(); err == nil && home != "" {
		return filepath.Join(home, "launcher", "menu-icons")
	}
	return filepath.Join(os.TempDir(), "launcher", "menu-icons")
}

func iconCachePath(src string, bakePx int32, aspect IconAspect) (string, error) {
	dir := iconCacheDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	h := sha256.New()
	_, _ = h.Write([]byte("launcher-icon-v4-corner-outward\n"))
	_, _ = h.Write([]byte(strings.TrimSpace(src)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(aspect.CacheKey()))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte{byte(bakePx >> 24), byte(bakePx >> 16), byte(bakePx >> 8), byte(bakePx)})
	sum := hex.EncodeToString(h.Sum(nil))
	return filepath.Join(dir, sum+".png"), nil
}

func iconCacheValid(cachePath, src string) bool {
	cacheFI, err := os.Stat(cachePath)
	if err != nil || cacheFI.Size() == 0 {
		return false
	}
	if isRemoteSource(src) {
		return true
	}
	srcFI, err := os.Stat(src)
	if err != nil {
		return false
	}
	return !srcFI.ModTime().After(cacheFI.ModTime())
}

func writeIconCache(cachePath string, data []byte) error {
	dir := filepath.Dir(cachePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	part, err := os.CreateTemp(dir, "icon-*.part")
	if err != nil {
		return err
	}
	partPath := part.Name()
	ok := false
	defer func() {
		_ = part.Close()
		if !ok {
			_ = os.Remove(partPath)
		}
	}()
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := part.Close(); err != nil {
		return err
	}
	ok = true
	if err := os.Rename(partPath, cachePath); err == nil {
		return nil
	}
	if err := copyFile(partPath, cachePath); err != nil {
		return err
	}
	_ = os.Remove(partPath)
	return nil
}

// prepareIconPNGBytes — crop/resize to aspect, rounded corners; PNG in memory.
func prepareIconPNGBytes(url string, raw []byte, bakePx int32, aspect IconAspect) ([]byte, bool) {
	for _, ext := range imageExtsForURL(url) {
		img := rl.LoadImageFromMemory(ext, raw, int32(len(raw)))
		if !rl.IsImageValid(img) {
			continue
		}
		prepareIconImageForAspect(img, bakePx, aspect)
		out := rl.ExportImageToMemory(*img, ".png")
		rl.UnloadImage(img)
		if len(out) > 0 {
			return out, true
		}
	}
	return nil, false
}

// loadPreparedIconBytes loads a menu icon, using a disk cache of resized PNGs when possible.
func loadPreparedIconBytes(src string, bakePx int32, aspect IconAspect) ([]byte, bool) {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil, false
	}
	if bakePx < 32 {
		bakePx = 32
	}
	if bakePx > textureMaxDimForRounding {
		bakePx = textureMaxDimForRounding
	}

	cachePath, err := iconCachePath(src, bakePx, aspect)
	if err == nil && iconCacheValid(cachePath, src) {
		if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
			return data, true
		}
	}

	raw, ok := loadImageBytes(src)
	if !ok {
		return nil, false
	}
	prepared, ok := prepareIconPNGBytes(src, raw, bakePx, aspect)
	if !ok {
		return nil, false
	}
	if cachePath != "" {
		_ = writeIconCache(cachePath, prepared)
	}
	return prepared, true
}
