package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// launcherLogLevel — мінімальний рівень для launcherDebugf / launcherInfof тощо.
// Чим вище значення, тим більше повідомлень (info ⊃ warn ⊃ error).
type launcherLogLevel int

const (
	lvlNone launcherLogLevel = iota
	lvlError
	lvlWarning
	lvlInfo
	lvlDebug
	lvlTrace
	lvlAll
)

var launcherLogLvl launcherLogLevel = lvlInfo

// launcherLogLevelFromEnv — LAUNCHER_LOG_LEVEL (і LAUNCHER_DEBUG як синонім warn|debug).
// За замовч.: info (як Raylib до SetTraceLogLevel).
func launcherLogLevelFromEnv() (launcherLogLevel, rl.TraceLogLevel) {
	for _, key := range []string{"LAUNCHER_LOG_LEVEL", "LAUNCHER_DEBUG"} {
		v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
		if v == "" {
			continue
		}
		if key == "LAUNCHER_DEBUG" {
			switch v {
			case "1", "true", "yes", "on":
				return lvlDebug, rl.LogDebug
			case "0", "false", "no", "off":
				return lvlInfo, rl.LogInfo
			}
			if parsed, ray, ok := parseLauncherLogLevel(v); ok {
				return parsed, ray
			}
			continue
		}
		if parsed, ray, ok := parseLauncherLogLevel(v); ok {
			return parsed, ray
		}
	}
	return lvlInfo, rl.LogInfo
}

func parseLauncherLogLevel(v string) (launcherLogLevel, rl.TraceLogLevel, bool) {
	switch v {
	case "none", "off", "silent", "quiet", "0":
		return lvlNone, rl.LogNone, true
	case "error", "err", "1":
		return lvlError, rl.LogError, true
	case "warn", "warning", "2":
		return lvlWarning, rl.LogWarning, true
	case "info", "3":
		return lvlInfo, rl.LogInfo, true
	case "debug", "dbg", "4":
		return lvlDebug, rl.LogDebug, true
	case "trace", "5":
		return lvlTrace, rl.LogTrace, true
	case "all", "verbose", "6":
		return lvlAll, rl.LogAll, true
	}
	if n, err := strconv.Atoi(v); err == nil {
		ray := rl.TraceLogLevel(n)
		if app, ok := appLevelFromRaylib(ray); ok {
			return app, ray, true
		}
	}
	return 0, 0, false
}

func appLevelFromRaylib(ray rl.TraceLogLevel) (launcherLogLevel, bool) {
	switch ray {
	case rl.LogNone:
		return lvlNone, true
	case rl.LogError, rl.LogFatal:
		return lvlError, true
	case rl.LogWarning:
		return lvlWarning, true
	case rl.LogInfo:
		return lvlInfo, true
	case rl.LogDebug:
		return lvlDebug, true
	case rl.LogTrace:
		return lvlTrace, true
	case rl.LogAll:
		return lvlAll, true
	default:
		return 0, false
	}
}

// applyLauncherLogLevel — Raylib TraceLog + поріг для launcher*Logf.
func applyLauncherLogLevel() {
	app, ray := launcherLogLevelFromEnv()
	launcherLogLvl = app
	rl.SetTraceLogLevel(ray)
}

func launcherLogEnabled(min launcherLogLevel) bool {
	if launcherLogLvl == lvlNone {
		return false
	}
	return min <= launcherLogLvl
}

func launcherLogf(min launcherLogLevel, prefix, format string, args ...any) {
	if !launcherLogEnabled(min) {
		return
	}
	msg := fmt.Sprintf(format, args...)
	if prefix != "" {
		fmt.Fprintf(os.Stderr, "launcher: %s: %s\n", prefix, msg)
	} else {
		fmt.Fprintf(os.Stderr, "launcher: %s\n", msg)
	}
}

func launcherLogErrorf(format string, args ...any) {
	launcherLogf(lvlError, "error", format, args...)
}

func launcherLogWarnf(format string, args ...any) {
	launcherLogf(lvlWarning, "warn", format, args...)
}

func launcherLogInfof(format string, args ...any) {
	launcherLogf(lvlInfo, "info", format, args...)
}

func launcherLogDebugf(format string, args ...any) {
	launcherLogf(lvlDebug, "debug", format, args...)
}
