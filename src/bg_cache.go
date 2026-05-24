package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// backgroundCacheDir — підготовлені фони меню (downscale до cover-розміру екрана) для швидкого завантаження.
func backgroundCacheDir() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_BG_CACHE_DIR")); d != "" {
		return d
	}
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_CACHE_DIR")); d != "" {
		return filepath.Join(d, "menu-backdrops")
	}
	if home, err := os.UserCacheDir(); err == nil && home != "" {
		return filepath.Join(home, "launcher", "menu-backdrops")
	}
	return filepath.Join(os.TempDir(), "launcher", "menu-backdrops")
}

func backgroundCachePath(src string, sw, sh int32) (string, error) {
	dir := backgroundCacheDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	h := sha256.New()
	_, _ = h.Write([]byte("launcher-backdrop-v1\n"))
	_, _ = h.Write([]byte(strings.TrimSpace(src)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte{byte(sw >> 24), byte(sw >> 16), byte(sw >> 8), byte(sw)})
	_, _ = h.Write([]byte{byte(sh >> 24), byte(sh >> 16), byte(sh >> 8), byte(sh)})
	sum := hex.EncodeToString(h.Sum(nil))
	return filepath.Join(dir, sum+".png"), nil
}

// prepareBackgroundImage downscales large sources to the pixel size needed for drawTextureCover at sw×sh.
func prepareBackgroundImage(img *rl.Image, sw, sh int32) {
	rl.ImageFormat(img, rl.UncompressedR8g8b8a8)
	w, h := img.Width, img.Height
	if w <= 0 || h <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	scale := max(float32(sw)/float32(w), float32(sh)/float32(h))
	if scale >= 1 {
		return
	}
	nw := int32(float32(w)*scale + 0.5)
	nh := int32(float32(h)*scale + 0.5)
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	rl.ImageResize(img, nw, nh)
}

func prepareBackgroundPNGBytes(url string, raw []byte, sw, sh int32) ([]byte, bool) {
	for _, ext := range imageExtsForURL(url) {
		img := rl.LoadImageFromMemory(ext, raw, int32(len(raw)))
		if !rl.IsImageValid(img) {
			continue
		}
		prepareBackgroundImage(img, sw, sh)
		out := rl.ExportImageToMemory(*img, ".png")
		rl.UnloadImage(img)
		if len(out) > 0 {
			return out, true
		}
	}
	return nil, false
}

// loadPreparedBackdropBytes loads a menu background, using a disk cache of screen-sized PNGs when possible.
func loadPreparedBackdropBytes(src string, sw, sh int32) ([]byte, bool) {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil, false
	}
	if sw < 320 {
		sw = 320
	}
	if sh < 200 {
		sh = 200
	}

	cachePath, err := backgroundCachePath(src, sw, sh)
	if err == nil && iconCacheValid(cachePath, src) {
		if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
			return data, true
		}
	}

	raw, ok := loadImageBytes(src)
	if !ok {
		return nil, false
	}
	prepared, ok := prepareBackgroundPNGBytes(src, raw, sw, sh)
	if !ok {
		return nil, false
	}
	if cachePath != "" {
		_ = writeIconCache(cachePath, prepared)
	}
	return prepared, true
}
