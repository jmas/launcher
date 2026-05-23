package main

import (
	"strings"
	"testing"
)

func TestCacheFileNameStable(t *testing.T) {
	t.Parallel()
	a := cacheFileNameForURL("https://example.com/a.nes")
	b := cacheFileNameForURL("https://example.com/a.nes")
	if a != b {
		t.Fatalf("cache names differ: %q vs %q", a, b)
	}
	if !strings.HasSuffix(a, ".nes") {
		t.Fatalf("expected .nes suffix, got %q", a)
	}
}
