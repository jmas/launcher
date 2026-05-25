package main

import "testing"

func TestLauncherWindowedFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_WINDOWED", "")
	if launcherWindowedFromEnv() {
		t.Fatal("expected unset")
	}
	t.Setenv("LAUNCHER_WINDOWED", "1")
	if !launcherWindowedFromEnv() {
		t.Fatal("expected windowed")
	}
	t.Setenv("LAUNCHER_WINDOWED", "false")
	if launcherWindowedFromEnv() {
		t.Fatal("expected not windowed")
	}
}

func TestLauncherInitWindowSize(t *testing.T) {
	t.Setenv("LAUNCHER_WINDOWED", "")
	t.Setenv("LAUNCHER_WINDOW_W", "")
	t.Setenv("LAUNCHER_WINDOW_H", "")
	w, h := launcherInitWindowSize()
	if w != 0 || h != 0 {
		t.Fatalf("fullscreen: got %d×%d", w, h)
	}

	t.Setenv("LAUNCHER_WINDOWED", "1")
	w, h = launcherInitWindowSize()
	if w != 1280 || h != 720 {
		t.Fatalf("default windowed: got %d×%d", w, h)
	}

	t.Setenv("LAUNCHER_WINDOW_W", "1024")
	t.Setenv("LAUNCHER_WINDOW_H", "768")
	w, h = launcherInitWindowSize()
	if w != 1024 || h != 768 {
		t.Fatalf("custom: got %d×%d", w, h)
	}
}
