package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// shouldHideLauncherForRunner — on macOS, hiding the GLFW window during mpv/RetroArch often
// crashes (NSException) or leaves GL/input broken; opt in with LAUNCHER_HIDE_FOR_RUNNER=1.
func shouldHideLauncherForRunner(runnerType string) bool {
	switch envTruthy("LAUNCHER_HIDE_FOR_RUNNER") {
	case envFalse:
		return false
	case envTrue:
		return true
	}
	if runnerType == "nes_game" {
		switch envTruthy("LAUNCHER_HIDE_FOR_NES") {
		case envTrue:
			return true
		case envFalse:
			return false
		}
	}
	if runtime.GOOS == "darwin" {
		return false
	}
	return true
}

func hideLauncherForRunner(runnerType string) bool {
	if !shouldHideLauncherForRunner(runnerType) {
		return false
	}
	rl.SetWindowState(rl.FlagWindowHidden)
	return true
}

// restoreLauncherAfterRunner shows the window and pumps input/GL after a hidden runner exits.
func restoreLauncherAfterRunner(didHide bool) {
	if didHide {
		rl.ClearWindowState(rl.FlagWindowHidden)
	}
	// Avoid raylib blocking in PollInputEvents while FLAG_WINDOW_MINIMIZED is set (glfwWaitEvents).
	rl.ClearWindowState(rl.FlagWindowMinimized)
	flushLauncherInputState()
}

// flushLauncherInputState drops stale key-down from before/during the runner (common when the window was hidden).
func flushLauncherInputState() {
	const n = 12
	dt := 1.0 / float64(menuTargetFPS())
	for i := 0; i < n; i++ {
		rl.PollInputEvents()
		rl.WaitTime(dt)
	}
}

// bestEffortBringLauncherToFront asks macOS to activate this process.
// Without this, after exiting fullscreen apps (mpv/RetroArch) the launcher window
// can be visible but not focused/frontmost.
func bestEffortBringLauncherToFront() {
	if runtime.GOOS != "darwin" {
		return
	}
	pid := os.Getpid()
	script := fmt.Sprintf(`tell application "System Events" to set frontmost of the first process whose unix id is %d to true`, pid)
	_ = exec.Command("osascript", "-e", script).Run()
}

// warmupLauncherFrame presents one frame so the GL swapchain recovers after another fullscreen app.
func warmupLauncherFrame(menu *menuConfig, backdrop *menuBackdrop) {
	sw, sh := screenSize()
	theme := menu.Theme()
	rl.BeginDrawing()
	rl.ClearBackground(theme.BG)
	drawMenuBackdropCover(backdrop, menu, sw, sh, 0)
	rl.EndDrawing()
}

func resumeLauncherUIAfterRunner(menu *menuConfig, backdrop *menuBackdrop, st *launcherState, didHide bool) {
	restoreLauncherAfterRunner(didHide)
	warmupLauncherFrame(menu, backdrop)
	bestEffortBringLauncherToFront()
	st.latchActionKeysUntilRelease()
}
