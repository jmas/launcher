package main

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const loadOverlayFadeSec = 0.4

// loadingUIParams — фон і шрифти для екрана завантаження (меню / дескриптор).
type loadingUIParams struct {
	menu     *menuConfig
	backdrop *menuBackdrop
	fonts    *menuUIFonts
	ui       uiStrings
	// DrawUnderlay малює поточний кадр меню (без Begin/EndDrawing). nil → мінімальний фон.
	DrawUnderlay func()
}

// loadProgressReport updates the loading overlay (percent -1 = indeterminate).
type loadProgressReport func(message string, percent int)

func runWithLoadingUI(p loadingUIParams, initialMsg string, work func(ctx context.Context, report loadProgressReport) error) error {
	ctx, cancel := newMenuLoadContext(context.Background())
	defer cancel()

	type result struct {
		err error
	}
	done := make(chan result, 1)
	var (
		mu      sync.Mutex
		msg     = initialMsg
		percent = -1
		spin    float32
	)
	report := func(m string, pct int) {
		mu.Lock()
		if m != "" {
			msg = m
		}
		percent = pct
		mu.Unlock()
	}

	go func() {
		done <- result{err: work(ctx, report)}
	}()

	started := time.Now()
	showDelay := loadUIShowDelay()
	fade := float32(0)
	theme := p.menu.Theme()

	for {
		rl.PollInputEvents()
		if rl.IsKeyPressed(rl.KeyEscape) {
			playUIPopSound()
			cancel()
		}

		select {
		case r := <-done:
			return r.err
		default:
			elapsed := time.Since(started)
			showOverlay := elapsed >= showDelay
			if showOverlay {
				step := menuFrameDT() / loadOverlayFadeSec
				if fade < 1 {
					fade += step
					if fade > 1 {
						fade = 1
					}
				}
				spin += menuFrameDT() * 5.5
			}

			mu.Lock()
			curMsg, curPct := msg, percent
			mu.Unlock()

			rl.BeginDrawing()
			if p.DrawUnderlay != nil {
				p.DrawUnderlay()
			} else {
				drawStartupUnderlay(p.menu, p.backdrop, p.fonts, p.ui)
			}
			if showOverlay && fade > 0 {
				drawSoftLoadingOverlay(theme, p.fonts, p.ui, curMsg, curPct, spin, fade)
			}
			rl.EndDrawing()
			rl.WaitTime(0.016)
		}
	}
}

func drawStartupUnderlay(menu *menuConfig, backdrop *menuBackdrop, fonts *menuUIFonts, ui uiStrings) {
	stub := &launcherState{}
	paint := menuScreenPaint{
		Menu: menu, Backdrop: backdrop, St: stub, Fonts: fonts, UI: ui, SkipModals: true,
	}
	paint.Draw()
}

// drawSoftLoadingOverlay — легке затемнення + смуга внизу (як у консольних меню).
func drawSoftLoadingOverlay(theme menuTheme, fonts *menuUIFonts, ui uiStrings, message string, percent int, spinPhase, fade float32) {
	if fade <= 0 {
		return
	}
	sw, sh := screenSize()
	lay := menuLayoutForScreen(sw, sh)
	alpha := uint8(float32(88) * fade)
	dim := theme.BG
	dim.A = alpha
	rl.DrawRectangle(0, 0, sw, sh, dim)

	if strings.TrimSpace(message) == "" {
		return
	}

	f := fonts.Regular
	titleFont := fonts.Medium
	pad := scaleU32(lay.S, 16)
	spinR := float32(scaleU32(lay.S, 14))
	gap := scaleU32(lay.S, 12)
	lineH := int32(lay.SubtitleFS) + scaleU32(lay.S, 4)
	barH := scaleU32(lay.S, 8)
	barGap := scaleU32(lay.S, 8)

	msg := truncateUITextToWidth(titleFont, message, lay.SubtitleFS, float32(sw-lay.M*2-pad*2)-spinR*2-float32(gap))
	msgW := rl.MeasureTextEx(titleFont, msg, lay.SubtitleFS, 1).X
	hint := ui.PrepCancelHint
	hintW := rl.MeasureTextEx(f, hint, lay.SubtitleFS*0.92, 1).X

	innerW := int32(msgW)
	if int32(hintW) > innerW {
		innerW = int32(hintW)
	}
	barW := scaleU32(lay.S, 200)
	if percent >= 0 && barW > innerW {
		innerW = barW
	}

	boxW := pad*2 + int32(spinR*2) + gap + innerW
	boxH := pad*2 + lineH
	if percent >= 0 {
		boxH += barGap + barH
	}
	if hint != "" {
		boxH += scaleU32(lay.S, 6) + int32(lay.SubtitleFS*0.92)
	}

	boxX := (sw - boxW) / 2
	boxY := sh - lay.M - boxH - scaleU32(lay.S, 20)

	panel := theme.BG
	panel.A = uint8(float32(230) * fade)
	corner := min(lay.CornerPx, boxH/3)
	drawRectRoundedXYWH(boxX, boxY, boxW, boxH, corner, panel)
	border := theme.Text
	border.A = uint8(float32(200) * fade)
	drawRectRoundedXYWH(boxX, boxY, boxW, boxH, corner, border)
	inset := modalBorderInset
	inner := theme.BG
	inner.A = panel.A
	drawRectRoundedXYWH(boxX+inset, boxY+inset, boxW-2*inset, boxH-2*inset, corner, inner)

	spinCX := boxX + pad + int32(spinR)
	spinCY := boxY + pad + lineH/2
	spinCol := theme.Text
	spinCol.A = uint8(float32(255) * fade)
	drawIndeterminateSpinner(spinCX, spinCY, spinR, spinPhase, spinCol)

	tx := spinCX + int32(spinR) + gap
	ty := boxY + pad
	textCol := theme.Text
	textCol.A = uint8(float32(255) * fade)
	drawUIText(titleFont, msg, tx, ty, lay.SubtitleFS, textCol)

	hy := ty + lineH + scaleU32(lay.S, 4)
	if percent >= 0 {
		barX := tx
		barY := ty + lineH + barGap
		track := theme.Separator
		track.A = uint8(float32(track.A) * fade)
		fill := theme.Text
		fill.A = uint8(float32(255) * fade)
		barCorner := min(barH/2, scaleU32(lay.S, 4))
		drawRectRoundedXYWH(barX, barY, barW, barH, barCorner, track)
		pct := percent
		if pct > 100 {
			pct = 100
		}
		fillW := barW * int32(pct) / 100
		if fillW > 0 {
			drawRectRoundedXYWH(barX, barY, fillW, barH, barCorner, fill)
		}
		hy = barY + barH + scaleU32(lay.S, 4)
	}
	if hint != "" {
		hintCol := theme.TextMuted
		hintCol.A = uint8(float32(hintCol.A) * fade)
		drawUIText(f, hint, tx, hy, lay.SubtitleFS*0.92, hintCol)
	}
}

// drawIndeterminateSpinner — класичний "loader" з хвостом (phase у радіанах).
func drawIndeterminateSpinner(cx, cy int32, radius float32, phase float32, color rl.Color) {
	const n = 12
	inner := radius * 0.42
	outer := radius * 0.92
	thick := radius * 0.16
	if thick < 2 {
		thick = 2
	}

	c := rl.NewVector2(float32(cx), float32(cy))
	for i := 0; i < n; i++ {
		t := float32(i) / float32(n-1) // 0 (head) .. 1 (tail)
		fade := (1 - t)
		fade = fade * fade

		col := color
		col.A = uint8(float32(color.A) * fade)

		ang := phase - t*2*math.Pi
		sa, ca := float32(math.Sin(float64(ang))), float32(math.Cos(float64(ang)))

		p0 := rl.NewVector2(c.X+ca*inner, c.Y+sa*inner)
		p1 := rl.NewVector2(c.X+ca*outer, c.Y+sa*outer)
		rl.DrawLineEx(p0, p1, thick, col)
	}
}
