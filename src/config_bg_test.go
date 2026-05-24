package main

import "testing"

func TestBackgroundImageOpacityFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_BG_OPACITY", "")
	if _, ok := backgroundImageOpacityFromEnv(); ok {
		t.Fatal("expected unset")
	}

	t.Setenv("LAUNCHER_BG_OPACITY", "0.85")
	op, ok := backgroundImageOpacityFromEnv()
	if !ok || op != 0.85 {
		t.Fatalf("got %v ok=%v", op, ok)
	}

	t.Setenv("LAUNCHER_BG_OPACITY", "2")
	op, ok = backgroundImageOpacityFromEnv()
	if !ok || op != 1 {
		t.Fatalf("clamp high: got %v", op)
	}

	t.Setenv("LAUNCHER_BG_OPACITY", "nope")
	if _, ok := backgroundImageOpacityFromEnv(); ok {
		t.Fatal("invalid should be unset")
	}
}

func TestMenuConfigBackgroundImageOpacity(t *testing.T) {
	t.Setenv("LAUNCHER_BG_OPACITY", "")

	noImage := menuConfig{}.backgroundImageOpacity()
	if noImage != 1 {
		t.Fatalf("no image: got %v", noImage)
	}

	def := menuConfig{BackgroundImage: "bg.jpg"}.backgroundImageOpacity()
	if def != defaultBackgroundImageOpacity {
		t.Fatalf("default: got %v want %v", def, defaultBackgroundImageOpacity)
	}

	json := menuConfig{BackgroundImage: "bg.jpg", BackgroundOpacity: 0.5}.backgroundImageOpacity()
	if json != 0.5 {
		t.Fatalf("json: got %v", json)
	}

	t.Setenv("LAUNCHER_BG_OPACITY", "0.9")
	env := menuConfig{BackgroundImage: "bg.jpg", BackgroundOpacity: 0.5}.backgroundImageOpacity()
	if env != 0.9 {
		t.Fatalf("env override: got %v", env)
	}
}
