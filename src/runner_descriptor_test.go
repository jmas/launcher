package main

import (
	"encoding/json"
	"testing"
)

func TestPatchDescriptorRelativeURLs(t *testing.T) {
	t.Parallel()
	source := "https://cdn.example/games/mario.json"
	raw := []byte(`{"type":"nes_game","url":"roms/mario.nes"}`)
	out, err := patchDescriptorRelativeURLs(source, raw)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	want := "https://cdn.example/games/roms/mario.nes"
	if doc.URL != want {
		t.Fatalf("url = %q, want %q", doc.URL, want)
	}
}

func TestPatchDescriptorAbsoluteURLUnchanged(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"type":"nes_game","url":"https://cdn.example/roms/mario.nes"}`)
	out, err := patchDescriptorRelativeURLs("https://cdn.example/games/mario.json", raw)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(raw) {
		t.Fatalf("expected unchanged bytes, got %s", out)
	}
}

func TestIsRemoteSource(t *testing.T) {
	t.Parallel()
	if !isRemoteSource("https://x/y.json") {
		t.Fatal("expected remote")
	}
	if isRemoteSource("/etc/game.json") {
		t.Fatal("expected local")
	}
}

func TestDescriptorJSONBool(t *testing.T) {
	t.Parallel()
	doc := map[string]json.RawMessage{
		"downloadable": json.RawMessage(`true`),
		"other":        json.RawMessage(`"true"`),
	}
	if !descriptorJSONBool(doc, "downloadable") {
		t.Fatal("expected true bool")
	}
	if !descriptorJSONBool(doc, "other") {
		t.Fatal("expected true string")
	}
	if descriptorJSONBool(doc, "missing") {
		t.Fatal("expected false")
	}
}
