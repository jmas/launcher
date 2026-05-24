package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIconCachePathStable(t *testing.T) {
	t.Setenv("LAUNCHER_ICON_CACHE_DIR", t.TempDir())
	sq := IconAspectSquare()
	a, err := iconCachePath("https://example.com/a.jpg", 288, sq)
	if err != nil {
		t.Fatal(err)
	}
	b, err := iconCachePath("https://example.com/a.jpg", 288, sq)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("paths differ: %q vs %q", a, b)
	}
	c, err := iconCachePath("https://example.com/a.jpg", 320, sq)
	if err != nil {
		t.Fatal(err)
	}
	if a == c {
		t.Fatal("expected different cache path for different bakePx")
	}
	d, err := iconCachePath("https://example.com/a.jpg", 288, IconAspect{16, 9})
	if err != nil {
		t.Fatal(err)
	}
	if a == d {
		t.Fatal("expected different cache path for different aspect")
	}
}

func TestIconCacheLocalInvalidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAUNCHER_ICON_CACHE_DIR", filepath.Join(dir, "icons"))

	src := filepath.Join(dir, "source.jpg")
	if err := os.WriteFile(src, []byte{0xff, 0xd8, 0xff, 0xd9}, 0o644); err != nil {
		t.Fatal(err)
	}

	cachePath, err := iconCachePath(src, 64, IconAspectSquare())
	if err != nil {
		t.Fatal(err)
	}
	if err := writeIconCache(cachePath, []byte("cached")); err != nil {
		t.Fatal(err)
	}
	if !iconCacheValid(cachePath, src) {
		t.Fatal("cache should be valid when source is older")
	}
	if err := os.WriteFile(src, []byte{0xff, 0xd8, 0xff, 0xd9, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	if iconCacheValid(cachePath, src) {
		t.Fatal("cache should be stale after source update")
	}
}

func TestIconCacheDirUsesTempWhenUnset(t *testing.T) {
	t.Setenv("LAUNCHER_ICON_CACHE_DIR", "")
	t.Setenv("LAUNCHER_CACHE_DIR", "")
	dir := iconCacheDir()
	if dir == "" {
		t.Fatal("empty icon cache dir")
	}
	if !filepath.IsAbs(dir) {
		t.Fatalf("expected absolute path, got %q", dir)
	}
}
