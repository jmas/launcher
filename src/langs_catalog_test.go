package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListAvailableLangs(t *testing.T) {
	dir := t.TempDir()
	for _, pair := range []struct{ code, label string }{
		{"en", `{"locale_label":"English","window_title":"x"}`},
		{"uk", `{"locale_label":"Українська","window_title":"x"}`},
		{"de", `{"locale_label":"Deutsch","window_title":"x"}`},
	} {
		if err := os.WriteFile(filepath.Join(dir, pair.code+".json"), []byte(pair.label), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LAUNCHER_LANGS_DIR", dir)

	langs, err := listAvailableLangs()
	if err != nil {
		t.Fatal(err)
	}
	if len(langs) != 3 {
		t.Fatalf("got %d langs", len(langs))
	}
	if langs[0].Code != "en" || langs[0].Label != "English" {
		t.Fatalf("first: %+v", langs[0])
	}
	if langs[2].Code != "uk" {
		t.Fatalf("order: %+v", langs)
	}
}

func TestCanonicalLangCode(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "en.json"), []byte(`{"window_title":"x"}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "uk.json"), []byte(`{"window_title":"x"}`), 0o644)
	t.Setenv("LAUNCHER_LANGS_DIR", dir)

	if _, ok := canonicalLangCode("fr"); ok {
		t.Fatal("fr should be unknown")
	}
	if c, ok := canonicalLangCode("ua"); !ok || c != "uk" {
		t.Fatalf("ua -> %q %v", c, ok)
	}
}
