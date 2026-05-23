package main

import (
	"os"
	"strconv"
	"strings"
)

const defaultMenuTargetFPS int32 = 30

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
