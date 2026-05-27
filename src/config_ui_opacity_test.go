package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestUIOpacityFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "")
	if _, ok := uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY"); ok {
		t.Fatal("unset should not be set")
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "0.5")
	op, ok := uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY")
	if !ok || op != 0.5 {
		t.Fatalf("half: got %v ok=%v", op, ok)
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "1")
	op, ok = uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY")
	if !ok || op != 1 {
		t.Fatalf("full: got %v ok=%v", op, ok)
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "2")
	op, ok = uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY")
	if !ok || op != 1 {
		t.Fatalf("clamp high: got %v", op)
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "nope")
	if _, ok := uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY"); ok {
		t.Fatal("invalid should be unset")
	}
}

func TestMenuThemeUIOpacityEnv(t *testing.T) {
	chrome := rl.NewColor(180, 200, 220, 255)
	white := themeUITextColor()

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "")
	def := menuTheme{}
	applyTextTheme(&def)
	applyChromeTheme(&def, chrome)
	wantRowDef := colorAlpha(chrome, themeOpRowActive).A
	if def.RowActive.A != wantRowDef {
		t.Fatalf("default row alpha: got %d want %d", def.RowActive.A, wantRowDef)
	}
	wantMutedDef := colorAlpha(white, themeOpTextMuted).A
	if def.TextMuted.A != wantMutedDef {
		t.Fatalf("default muted alpha: got %d want %d", def.TextMuted.A, wantMutedDef)
	}
	if def.Text != white {
		t.Fatalf("text should be white: got %+v", def.Text)
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "1")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "1")
	opaque := menuTheme{}
	applyTextTheme(&opaque)
	applyChromeTheme(&opaque, chrome)
	if opaque.RowActive.A != 255 {
		t.Fatalf("surface=1 row alpha: got %d want 255", opaque.RowActive.A)
	}
	if opaque.TextMuted.A != 255 {
		t.Fatalf("soft=1 muted alpha: got %d want 255", opaque.TextMuted.A)
	}
	if opaque.ScrollTrack.A != opaque.RowActive.A {
		t.Fatal("surface=1: scroll track should match row highlight")
	}
	if opaque.ScrollThumb.A != opaque.TextMuted.A {
		t.Fatal("soft=1: scroll thumb should match muted text")
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "0.5")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "0.5")
	half := menuTheme{}
	applyTextTheme(&half)
	applyChromeTheme(&half, chrome)
	if half.RowActive.A != 128 {
		t.Fatalf("surface=0.5 row alpha: got %d want 128", half.RowActive.A)
	}
	if half.TextMuted.A != 128 {
		t.Fatalf("soft=0.5 muted alpha: got %d want 128", half.TextMuted.A)
	}
	if half.ScrollThumb.A != half.TextMuted.A {
		t.Fatal("soft=0.5: scroll thumb should match muted text")
	}
}

func TestThemeSelectedPulseAlphaMin(t *testing.T) {
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "")
	if got := themeSelectedPulseAlphaMin(); got != themeSelTextAlphaMin {
		t.Fatalf("default pulse min: got %v", got)
	}
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "1")
	if got := themeSelectedPulseAlphaMin(); got != 255 {
		t.Fatalf("soft=1 pulse min: got %v want 255", got)
	}
}
