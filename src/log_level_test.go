package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestLauncherLogLevelFromEnv(t *testing.T) {
	t.Setenv("LAUNCHER_LOG_LEVEL", "")
	t.Setenv("LAUNCHER_DEBUG", "")
	app, ray := launcherLogLevelFromEnv()
	if app != lvlInfo || ray != rl.LogInfo {
		t.Fatalf("default: app=%v ray=%v", app, ray)
	}

	cases := []struct {
		env     string
		app     launcherLogLevel
		ray     rl.TraceLogLevel
		debugKV string
	}{
		{"none", lvlNone, rl.LogNone, ""},
		{"warn", lvlWarning, rl.LogWarning, ""},
		{"debug", lvlDebug, rl.LogDebug, ""},
		{"4", lvlDebug, rl.LogDebug, ""},
		{"", lvlDebug, rl.LogDebug, "1"},
		{"", lvlInfo, rl.LogInfo, "0"},
	}
	for _, tc := range cases {
		t.Setenv("LAUNCHER_LOG_LEVEL", tc.env)
		if tc.debugKV != "" {
			t.Setenv("LAUNCHER_DEBUG", tc.debugKV)
		} else {
			t.Setenv("LAUNCHER_DEBUG", "")
		}
		app, ray = launcherLogLevelFromEnv()
		if app != tc.app || ray != tc.ray {
			t.Fatalf("LAUNCHER_LOG_LEVEL=%q LAUNCHER_DEBUG=%q: got app=%v ray=%v want app=%v ray=%v",
				tc.env, tc.debugKV, app, ray, tc.app, tc.ray)
		}
	}
}

func TestLauncherLogEnabled(t *testing.T) {
	launcherLogLvl = lvlWarning
	if launcherLogEnabled(lvlInfo) {
		t.Fatal("info should be disabled at warn level")
	}
	if !launcherLogEnabled(lvlWarning) || !launcherLogEnabled(lvlError) {
		t.Fatal("warn/error should be enabled at warn level")
	}
	launcherLogLvl = lvlNone
	if launcherLogEnabled(lvlError) {
		t.Fatal("nothing at none level")
	}
}
