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
	base := rl.NewColor(200, 200, 200, 255)

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "")
	def := defaultMenuTheme()
	applyColorTheme(&def, base)
	wantRowDef := colorAlpha(base, themeOpRowActive).A
	if def.RowActive.A != wantRowDef {
		t.Fatalf("default row alpha: got %d want %d", def.RowActive.A, wantRowDef)
	}
	wantMutedDef := colorAlpha(base, themeOpMuted).A
	if def.TextMuted.A != wantMutedDef {
		t.Fatalf("default muted alpha: got %d want %d", def.TextMuted.A, wantMutedDef)
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "1")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "1")
	opaque := defaultMenuTheme()
	applyColorTheme(&opaque, base)
	if opaque.RowActive.A != 255 {
		t.Fatalf("surface=1 row alpha: got %d want 255", opaque.RowActive.A)
	}
	if opaque.TextMuted.A != 255 {
		t.Fatalf("soft=1 muted alpha: got %d want 255", opaque.TextMuted.A)
	}
	if opaque.ScrollTrack.A != opaque.ScrollThumb.A {
		t.Fatal("with both env set, scroll track and thumb should match")
	}

	t.Setenv("LAUNCHER_UI_SURFACE_OPACITY", "0.5")
	t.Setenv("LAUNCHER_UI_SOFT_OPACITY", "0.5")
	half := defaultMenuTheme()
	applyColorTheme(&half, base)
	if half.RowActive.A != 128 {
		t.Fatalf("surface=0.5 row alpha: got %d want 128", half.RowActive.A)
	}
	if half.TextMuted.A != 128 {
		t.Fatalf("soft=0.5 muted alpha: got %d want 128", half.TextMuted.A)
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
