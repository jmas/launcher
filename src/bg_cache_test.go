package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackgroundCachePathStable(t *testing.T) {
	t.Setenv("LAUNCHER_BG_CACHE_DIR", t.TempDir())
	a, err := backgroundCachePath("content/images/bg.jpg", 1920, 1080)
	if err != nil {
		t.Fatal(err)
	}
	b, err := backgroundCachePath("content/images/bg.jpg", 1920, 1080)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("paths differ: %q vs %q", a, b)
	}
	c, err := backgroundCachePath("content/images/bg.jpg", 1280, 720)
	if err != nil {
		t.Fatal(err)
	}
	if a == c {
		t.Fatal("expected different cache path for different screen size")
	}
}

func TestBackgroundCacheLocalInvalidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAUNCHER_BG_CACHE_DIR", filepath.Join(dir, "backdrops"))

	src := filepath.Join(dir, "source.jpg")
	if err := os.WriteFile(src, []byte{0xff, 0xd8, 0xff, 0xd9}, 0o644); err != nil {
		t.Fatal(err)
	}

	cachePath, err := backgroundCachePath(src, 1920, 1080)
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

func TestBackgroundCacheDirUsesTempWhenUnset(t *testing.T) {
	t.Setenv("LAUNCHER_BG_CACHE_DIR", "")
	t.Setenv("LAUNCHER_CACHE_DIR", "")
	dir := backgroundCacheDir()
	if dir == "" {
		t.Fatal("empty background cache dir")
	}
	if !filepath.IsAbs(dir) {
		t.Fatalf("expected absolute path, got %q", dir)
	}
}
