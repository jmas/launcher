package main

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"
)

// menuLoadTimeoutSec reads LAUNCHER_MENU_LOAD_TIMEOUT_SEC (seconds).
// Empty or 0 = no limit (for very slow remote menus). Same idea as LAUNCHER_RUNNER_TIMEOUT_SEC.
func menuLoadTimeoutSec() time.Duration {
	v := strings.TrimSpace(os.Getenv("LAUNCHER_MENU_LOAD_TIMEOUT_SEC"))
	if v == "" || v == "0" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}

// newMenuLoadContext wraps parent with cancel; applies LAUNCHER_MENU_LOAD_TIMEOUT_SEC when set.
func newMenuLoadContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	if d := menuLoadTimeoutSec(); d > 0 {
		ctx, timeoutCancel := context.WithTimeout(ctx, d)
		return ctx, func() {
			timeoutCancel()
			cancel()
		}
	}
	return ctx, cancel
}

func isMenuLoadCancelErr(err error) bool {
	return isDownloadCancelErr(err)
}

// loadUIShowDelay — затримка перед показом лоадера (LAUNCHER_LOAD_UI_DELAY_SEC / _MS).
// За замовчуванням 100 с: короткі завантаження не блимають; довгі — отримують індикатор.
func loadUIShowDelay() time.Duration {
	if v := strings.TrimSpace(os.Getenv("LAUNCHER_LOAD_UI_DELAY_MS")); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil && n >= 0 {
			return time.Duration(n) * time.Millisecond
		}
	}
	v := strings.TrimSpace(os.Getenv("LAUNCHER_LOAD_UI_DELAY_SEC"))
	if v == "" {
		return 100 * time.Second
	}
	if v == "0" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 100 * time.Second
	}
	return time.Duration(n) * time.Second
}
