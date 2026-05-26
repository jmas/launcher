package main

import "testing"

func TestQuitAllowedFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_ALLOW_QUIT", "")
	if !quitAllowedFromEnv() {
		t.Fatal("expected quit allowed when unset")
	}
	t.Setenv("LAUNCHER_ALLOW_QUIT", "1")
	if !quitAllowedFromEnv() {
		t.Fatal("expected quit allowed")
	}
	t.Setenv("LAUNCHER_ALLOW_QUIT", "0")
	if quitAllowedFromEnv() {
		t.Fatal("expected quit disallowed")
	}
	t.Setenv("LAUNCHER_ALLOW_QUIT", "false")
	if quitAllowedFromEnv() {
		t.Fatal("expected quit disallowed for false")
	}
}
