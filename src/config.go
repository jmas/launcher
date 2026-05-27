package main

import (
	"os"
	"strconv"
	"strings"
)

const defaultMenuTargetFPS int32 = 30

// defaultBackgroundImageOpacity — непрозорість backgroundImage (0…1), якщо немає JSON і LAUNCHER_BG_OPACITY.
const defaultBackgroundImageOpacity float32 = 0.25

// uiOpacityFromEnv — LAUNCHER_UI_*_OPACITY (0…1); абсолютна непрозорість (1 = суцільний колір).
func uiOpacityFromEnv(key string) (float32, bool) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return 0, false
	}
	x := float32(f)
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	return x, true
}

// uiSurfaceOpacityFromEnv — LAUNCHER_UI_SURFACE_OPACITY: непрозорість chrome (рядок, трек, рамки) з menu.json color.
func uiSurfaceOpacityFromEnv() (float32, bool) {
	return uiOpacityFromEnv("LAUNCHER_UI_SURFACE_OPACITY")
}

// uiSoftOpacityFromEnv — LAUNCHER_UI_SOFT_OPACITY: приглушений білий текст, підказка, повзунок скролбару (color).
func uiSoftOpacityFromEnv() (float32, bool) {
	return uiOpacityFromEnv("LAUNCHER_UI_SOFT_OPACITY")
}

// backgroundImageOpacityFromEnv — LAUNCHER_BG_OPACITY (0…1); перекриває backgroundOpacity у menu.json.
func backgroundImageOpacityFromEnv() (float32, bool) {
	v := strings.TrimSpace(os.Getenv("LAUNCHER_BG_OPACITY"))
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return 0, false
	}
	x := float32(f)
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	return x, true
}

type envTri int

const (
	envUnset envTri = iota
	envFalse
	envTrue
)

func envBoolTruthy(key string) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func envTruthy(key string) envTri {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return envTrue
	case "0", "false", "no", "off":
		return envFalse
	default:
		return envUnset
	}
}

// menuSourceFromArgs — os.Args[1] (menu path or URL), else LAUNCHER_MENU.
func menuSourceFromArgs() string {
	if len(os.Args) > 1 {
		if p := strings.TrimSpace(os.Args[1]); p != "" {
			return p
		}
	}
	return strings.TrimSpace(os.Getenv("LAUNCHER_MENU"))
}

func closeBeforeRunnerFromEnv() bool {
	return os.Getenv("LAUNCHER_CLOSE_BEFORE_RUNNER") == "1" ||
		os.Getenv("LAUNCHER_CLOSE_BEFORE_MPV") == "1"
}

// quitAllowedFromEnv — LAUNCHER_ALLOW_QUIT (1/true/yes/on за замовч.): вихід з launcher (Esc на корені, закриття вікна).
func quitAllowedFromEnv() bool {
	switch envTruthy("LAUNCHER_ALLOW_QUIT") {
	case envFalse:
		return false
	default:
		return true
	}
}

// launcherWindowedFromEnv — LAUNCHER_WINDOWED (1/true/yes/on): windowed instead of fullscreen.
func launcherWindowedFromEnv() bool {
	return envBoolTruthy("LAUNCHER_WINDOWED")
}

// launcherInitWindowSize — windowed: LAUNCHER_WINDOW_W/H or 1280×720; fullscreen: 0×0 (native).
func launcherInitWindowSize() (w, h int32) {
	if !launcherWindowedFromEnv() {
		return 0, 0
	}
	const defW, defH int32 = 1280, 720
	w, h = defW, defH
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_WINDOW_W")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 320 && n <= 8192 {
			w = int32(n)
		}
	}
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_WINDOW_H")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 200 && n <= 8192 {
			h = int32(n)
		}
	}
	return w, h
}

// menuTargetFPS — LAUNCHER_FPS (1…120); за замовч. 30.
func menuTargetFPS() int32 {
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_FPS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 120 {
			return int32(n)
		}
	}
	return defaultMenuTargetFPS
}

func uiRefPixelsFromEnv() int32 {
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_UI_REF")); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= 320 && n <= 8192 {
			return int32(n)
		}
	}
	if envBoolTruthy("LAUNCHER_TV") {
		return 640
	}
	return 960
}

func uiScaleMinFromEnv() float32 {
	const def = float32(0.45)
	v := strings.TrimSpace(os.Getenv("LAUNCHER_UI_SCALE_MIN"))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return def
	}
	x := float32(f)
	if x < 0.2 || x > 2 {
		return def
	}
	return x
}

func uiScaleMaxFromEnv() float32 {
	def := float32(10)
	if envBoolTruthy("LAUNCHER_TV") {
		def = 16
	}
	v := strings.TrimSpace(os.Getenv("LAUNCHER_UI_SCALE_MAX"))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 32)
	if err != nil {
		return def
	}
	x := float32(f)
	if x < 0.5 || x > 24 {
		return def
	}
	return x
}

func uiUserScaleFromEnv() float32 {
	m := float32(1)
	for _, key := range []string{"LAUNCHER_UI_SCALE", "LAUNCHER_UI_EXTRA"} {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			continue
		}
		f, err := strconv.ParseFloat(v, 32)
		if err != nil {
			continue
		}
		x := float32(f)
		if x < 0.25 || x > 4 {
			continue
		}
		m *= x
	}
	return m
}

func uiFontRasterMaxFromEnv() int32 {
	const def int32 = 168
	v := strings.TrimSpace(os.Getenv("LAUNCHER_UI_FONT_MAX"))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 48 {
		return def
	}
	if n > 256 {
		return 256
	}
	return int32(n)
}

func uiComfortBoost(minSide int32) float32 {
	b := float32(1)
	if envBoolTruthy("LAUNCHER_TV") {
		b *= 1.58
	}
	switch {
	case minSide >= 3200:
		b *= 1.12
	case minSide >= 2160:
		b *= 1.08
	case minSide >= 1600:
		b *= 1.04
	}
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_UI_TEXT")); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			x := float32(f)
			if x >= 0.75 && x <= 2.5 {
				b *= x
			}
		}
	}
	return b
}
