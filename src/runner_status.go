package main

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const launcherStatusPrefix = "LAUNCHER_STATUS: "

// runnerStatusUI mirrors runner stderr status until the runner sends LAUNCHER_STATUS: hide.
type runnerStatusUI struct {
	menu     *menuConfig
	backdrop *menuBackdrop
	fonts    *menuUIFonts
	ui       uiStrings
}

func (u *runnerStatusUI) draw(message string) {
	u.drawProgress(message, -1, false, 0)
}

func (u *runnerStatusUI) drawSpinner(message string, spinPhase float32) {
	u.drawProgress(message, -1, false, spinPhase)
}

// drawProgress shows a modal status; percent 0–100 draws a bar, -1 shows a spinner (phase in radians).
func (u *runnerStatusUI) drawProgress(message string, percent int, showCancel bool, spinPhase float32) {
	if u == nil || strings.TrimSpace(message) == "" {
		return
	}
	sw, sh := screenSize()
	lay := menuLayoutForScreen(sw, sh)
	theme := u.menu.Theme()
	titleFont := u.fonts.Title

	rl.BeginDrawing()
	rl.ClearBackground(theme.BG)
	drawMenuBackdropCover(u.backdrop, u.menu, sw, sh, menuFrameDT())

	boxH := scaleU32(lay.S, 96)
	if percent >= 0 {
		boxH += scaleU32(lay.S, 28)
	} else {
		boxH += scaleU32(lay.S, 56)
	}
	subtitle := ""
	if showCancel {
		subtitle = u.ui.PrepCancelHint
	}
	drawModalDialog(sw, sh, lay, theme, modalDialog{
		Title:        message,
		TitleFont:    titleFont,
		TitleSize:    lay.TitleFS,
		TitleColor:   theme.Text,
		Subtitle:     subtitle,
		SubtitleFont: u.fonts.Regular,
		SubtitleSize: lay.SubtitleFS,
	}, modalDialogBox{MaxWidth: scaleU32(lay.S, 560), Height: boxH})

	if percent < 0 {
		spinR := float32(scaleU32(lay.S, 22))
		cx := sw / 2
		// Keep a consistent bottom padding so the spinner doesn't hug the border at larger UI scales.
		boxY := (sh - boxH) / 2
		padBottom := scaleU32(lay.S, 26)
		cy := boxY + boxH - padBottom - int32(spinR)
		drawIndeterminateSpinner(cx, cy, spinR, spinPhase, theme.Text)
	}

	if percent >= 0 {
		maxW := min(sw-lay.M*2, scaleU32(lay.S, 560))
		pad := scaleU32(lay.S, 20)
		innerW := maxW - 2*pad
		if innerW < 40 {
			innerW = 40
		}
		boxX := (sw - maxW) / 2
		boxY := (sh - boxH) / 2
		barH := scaleU32(lay.S, 14)
		barY := boxY + boxH - pad - barH
		barX := boxX + pad
		track := theme.Separator
		fill := theme.Text
		if percent > 100 {
			percent = 100
		}
		fillW := innerW * int32(percent) / 100
		barCorner := min(barH/2, scaleU32(lay.S, 8))
		drawRectRoundedXYWH(barX, barY, innerW, barH, barCorner, track)
		if fillW > 0 {
			drawRectRoundedXYWH(barX, barY, fillW, barH, barCorner, fill)
		}
	}

	rl.EndDrawing()
}

// runnerExecHooks configures runRunner; optional status UI follows LAUNCHER_STATUS lines on stderr.
type runnerExecHooks struct {
	onHide   func() bool
	statusUI *runnerStatusUI
	stopCh   <-chan struct{} // receives when remote Stop is pressed
}

// parseLauncherStatusLine reports whether the line was a LAUNCHER_STATUS protocol message.
func parseLauncherStatusLine(line string, status *string, hide func()) bool {
	if !strings.HasPrefix(line, launcherStatusPrefix) {
		return false
	}
	msg := strings.TrimSpace(strings.TrimPrefix(line, launcherStatusPrefix))
	switch msg {
	case "hide":
		hide()
	case "":
		return true
	default:
		*status = msg
	}
	return true
}
