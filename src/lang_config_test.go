package main

import (
	"path/filepath"
	"testing"
)

func TestWriteLangConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lang.sh")
	t.Setenv("LAUNCHER_LANG_CONFIG", path)

	if err := writeLangConfig("uk"); err != nil {
		t.Fatal(err)
	}
	if got := readLangConfig(); got != "uk" {
		t.Fatalf("read %q", got)
	}
	if !langConfigExists() {
		t.Fatal("langConfigExists")
	}
}

func TestWriteLangConfigInvalid(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LAUNCHER_LANG_CONFIG", filepath.Join(dir, "lang.sh"))
	if err := writeLangConfig("fr"); err == nil {
		t.Fatal("expected error for unsupported lang")
	}
}
