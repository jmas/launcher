package main

import (
	"context"
	"testing"
	"time"
)

func TestMenuLoadTimeoutSec(t *testing.T) {
	t.Setenv("LAUNCHER_MENU_LOAD_TIMEOUT_SEC", "")
	if menuLoadTimeoutSec() != 0 {
		t.Fatalf("unset: got %v", menuLoadTimeoutSec())
	}
	t.Setenv("LAUNCHER_MENU_LOAD_TIMEOUT_SEC", "0")
	if menuLoadTimeoutSec() != 0 {
		t.Fatalf("0: got %v", menuLoadTimeoutSec())
	}
	t.Setenv("LAUNCHER_MENU_LOAD_TIMEOUT_SEC", "120")
	if d := menuLoadTimeoutSec(); d != 120*time.Second {
		t.Fatalf("120: got %v", d)
	}
}

func TestLoadUIShowDelayDefault(t *testing.T) {
	t.Setenv("LAUNCHER_LOAD_UI_DELAY_MS", "")
	t.Setenv("LAUNCHER_LOAD_UI_DELAY_SEC", "")
	if d := loadUIShowDelay(); d != 100*time.Second {
		t.Fatalf("default delay = %v, want 100s", d)
	}
	t.Setenv("LAUNCHER_LOAD_UI_DELAY_MS", "250")
	if d := loadUIShowDelay(); d != 250*time.Millisecond {
		t.Fatalf("ms override = %v", d)
	}
}

func TestNewMenuLoadContextTimeout(t *testing.T) {
	t.Setenv("LAUNCHER_MENU_LOAD_TIMEOUT_SEC", "1")
	ctx, cancel := newMenuLoadContext(context.Background())
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("expected deadline")
	}
	if time.Until(deadline) > 2*time.Second || time.Until(deadline) < 0 {
		t.Fatalf("unexpected deadline: %v", deadline)
	}
}
