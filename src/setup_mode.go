//go:build unix || windows

package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"launcher-test/src/remoteserver"
)

type setupPhase int

const (
	setupPhaseLang setupPhase = iota
	setupPhaseWifi
)

// runSetupMode — language pick → WiFi provisioning → exit 0 for OS reboot.
func runSetupMode() {
	applyLauncherLogLevel()
	setLauncherConfigFlags()

	langChoices, err := listAvailableLangs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: setup langs: %v\n", err)
		os.Exit(1)
	}

	phase := setupPhaseWifi
	lang := readLangConfig()
	if lang == "" {
		phase = setupPhaseLang
		lang = defaultLangCode()
		if len(langChoices) == 1 {
			lang = langChoices[0].Code
			_ = writeLangConfig(lang)
			phase = setupPhaseWifi
		}
	}
	ui, err := uiForLocale(lang)
	if err != nil {
		fmt.Fprintf(os.Stderr, "launcher: i18n: %v\n", err)
		os.Exit(1)
	}

	title := ui.SetupWindowTitle
	if strings.TrimSpace(title) == "" {
		title = "Setup"
	}
	initLauncherWindow(title)
	initLauncherAudio()

	var uiFonts menuUIFonts
	sw, sh := screenSize()
	px := interRasterBasePx(sw, sh)
	uiFonts.load(px)
	defer uiFonts.unload()

	apSSID := setupAPSSIDFromEnv()
	langSel := langChoiceIndex(langChoices, lang)

	langNotify := make(chan string, 2)
	remoteSrv := startRemoteServerSetup(setupRemoteParams{
		ui:         ui,
		lang:       lang,
		apSSID:     apSSID,
		phase:      phase,
		langNotify: langNotify,
		onLangReload: func(newLang string) {
			if u, err := uiForLocale(newLang); err == nil {
				ui = u
				rl.SetWindowTitle(ui.SetupWindowTitle)
			}
		},
	})
	var qr qrPanel
	defer func() {
		qr.unload()
		if remoteSrv != nil {
			_ = remoteSrv.Stop()
		}
		closeLauncherAudio()
		rl.CloseWindow()
	}()

	theme := menuTheme{BG: rl.NewColor(12, 12, 12, 255)}
	applyTextTheme(&theme)
	applyChromeTheme(&theme, themeDefaultChromeColor())

	var pageURL string
	if remoteSrv != nil {
		pageURL = remoteSrv.BaseURL()
	}

	advanceAfterLang := func(choice string) {
		if u, err := uiForLocale(choice); err == nil {
			ui = u
			rl.SetWindowTitle(ui.SetupWindowTitle)
		}
		if remoteSrv != nil {
			remoteSrv.SetWebUI(remoteWebUI(ui, choice, apSSID))
			remoteSrv.SetSetupPhase(remoteserver.SetupPhaseWifi)
		}
		phase = setupPhaseWifi
		log.Printf("launcher:setup: language %s", choice)
	}

	for !rl.WindowShouldClose() {
		select {
		case picked := <-langNotify:
			advanceAfterLang(picked)
		default:
		}

		if remoteSrv != nil {
			select {
			case <-remoteSrv.SetupDone():
				log.Printf("launcher:setup: WiFi saved, exiting for reboot")
				os.Exit(0)
			default:
			}
		}

		if phase == setupPhaseLang && len(langChoices) > 0 {
			if sel, ok := pollSetupLangKey(langSel, len(langChoices)); ok {
				playUIPopSound()
				langSel = sel
			}
			if menuConfirmKeyPressed() {
				playUIPopSound()
				choice := langChoices[langSel].Code
				if err := writeLangConfig(choice); err != nil {
					log.Printf("launcher:setup: lang: %v", err)
				} else {
					advanceAfterLang(choice)
				}
			}
		}

		rl.BeginDrawing()
		rl.ClearBackground(theme.BG)
		switch phase {
		case setupPhaseLang:
			drawSetupLangScreen(sw, sh, &uiFonts, ui, theme, langChoices, langSel)
		default:
			drawSetupWifiScreen(sw, sh, &uiFonts, ui, theme, &qr, pageURL, apSSID)
		}
		rl.EndDrawing()
	}
}

func pollSetupLangKey(sel, count int) (newSel int, ok bool) {
	if count <= 0 {
		return sel, false
	}
	maxDigit := count
	if maxDigit > 9 {
		maxDigit = 9
	}
	for d := 1; d <= maxDigit; d++ {
		key := rl.KeyZero + int32(d)
		kp := rl.KeyKp0 + int32(d)
		if rl.IsKeyPressed(key) || rl.IsKeyPressed(kp) {
			return d - 1, true
		}
	}
	if keyPressedOrRepeat(rl.KeyUp) || keyPressedOrRepeat(rl.KeyKp8) {
		return (sel - 1 + count) % count, true
	}
	if keyPressedOrRepeat(rl.KeyDown) || keyPressedOrRepeat(rl.KeyKp2) {
		return (sel + 1) % count, true
	}
	return sel, false
}

type setupRemoteParams struct {
	ui           uiStrings
	lang         string
	apSSID       string
	phase        setupPhase
	langNotify   chan string
	onLangReload func(string)
}

func startRemoteServerSetup(p setupRemoteParams) *remoteserver.Server {
	if !remoteEnabledFromEnv() {
		log.Printf("launcher:setup: remote disabled (set LAUNCHER_REMOTE=1)")
		return nil
	}
	rphase := remoteserver.SetupPhaseWifi
	if p.phase == setupPhaseLang {
		rphase = remoteserver.SetupPhaseLang
	}
	srv, err := remoteserver.Start(remoteserver.Config{
		Port:        remotePortFromEnv(),
		Iface:       remoteIfaceFromEnv(),
		PIN:         remotePINFromEnv(),
		WebUI:       remoteWebUI(p.ui, p.lang, p.apSSID),
		SetupMode:   true,
		SetupPhase:  rphase,
		SetupAPSSID: p.apSSID,
		LangReady:   langConfigExists,
		SaveWifi: func(ssid, password string) error {
			return writeWifiConfig(ssid, password)
		},
		SaveLang: writeLangConfig,
		ValidateLang: func(code string) bool {
			_, ok := canonicalLangCode(code)
			return ok
		},
		OnLangSaved: func(lang string) {
			if p.onLangReload != nil {
				p.onLangReload(lang)
			}
			select {
			case p.langNotify <- lang:
			default:
			}
		},
	})
	if err != nil {
		log.Printf("launcher:setup: remote disabled: %v", err)
		return nil
	}
	return srv
}

func drawSetupLangScreen(sw, sh int32, fonts *menuUIFonts, ui uiStrings, theme menuTheme, choices []LangChoice, sel int) {
	lay := menuLayoutForScreen(sw, sh)
	titleFont := fonts.Title
	if !rl.IsFontValid(titleFont) {
		titleFont = fonts.Regular
	}
	cx := sw / 2
	y := lay.M + scaleU32(lay.S, 8)
	drawUITextCentered(titleFont, "①", cx, y, lay.TitleFS*1.2, theme.Text)
	y += int32(lay.TitleFS*1.2) + lay.TextGap
	drawUITextCentered(titleFont, ui.SetupLangTitle, cx, y, lay.TitleFS, theme.Text)
	y += int32(lay.TitleFS) + lay.TextGap*2

	maxVisible := int((sh - y - scaleU32(lay.S, 56)) / (int32(lay.SubtitleFS*1.15) + lay.TextGap*2))
	if maxVisible < 1 {
		maxVisible = 1
	}
	scroll := 0
	if sel >= maxVisible {
		scroll = sel - maxVisible + 1
	}

	fs := lay.SubtitleFS * 1.15
	rowH := int32(fs) + lay.TextGap*2
	cardW := sw - lay.M*2
	cardX := lay.M
	rowCorner := min(lay.CornerPx, rowH/3)
	for i := scroll; i < len(choices) && i < scroll+maxVisible; i++ {
		c := choices[i]
		if i == sel {
			drawRectRoundedXYWH(cardX, y, cardW, rowH, rowCorner, theme.RowActive)
		}
		col := theme.TextMuted
		if i == sel {
			col = theme.Text
		}
		line := strconv.Itoa(i+1) + "   " + c.Label
		textY := y + (rowH-int32(fs))/2
		drawUITextCentered(fonts.Regular, line, cx, textY, fs, col)
		y += rowH
	}

	y = sh - scaleU32(lay.S, 48)
	drawUITextCentered(fonts.Regular, ui.SetupLangKeys, cx, y, lay.FooterFS, theme.TextMuted)
}

func drawSetupWifiScreen(sw, sh int32, fonts *menuUIFonts, ui uiStrings, theme menuTheme, qr *qrPanel, pageURL, apSSID string) {
	lay := menuLayoutForScreen(sw, sh)
	titleFont := fonts.Title
	if !rl.IsFontValid(titleFont) {
		titleFont = fonts.Regular
	}
	cx := sw / 2
	y := lay.M + scaleU32(lay.S, 8)
	maxW := float32(sw - lay.M*2)

	steps := []string{ui.SetupStep2, ui.SetupStep3}
	if apSSID != "" {
		steps = []string{
			fmt.Sprintf(ui.SetupStep1Fmt, apSSID),
			ui.SetupStep2,
			ui.SetupStep3,
		}
	}

	for i, step := range steps {
		for _, line := range wrapUITextToWidth(fonts.Regular, step, lay.SubtitleFS, maxW, 3) {
			if i == 0 && apSSID != "" && strings.Contains(line, apSSID) {
				drawSetupStepWithHighlight(fonts, cx, y, line, apSSID, lay.SubtitleFS, theme)
			} else {
				drawUITextCentered(fonts.Regular, line, cx, y, lay.SubtitleFS, theme.Text)
			}
			y += int32(lay.SubtitleFS) + lay.TextGap
		}
		y += lay.TextGap
	}

	if pageURL != "" {
		qrY := y + scaleU32(lay.S, 16)
		drawQRPanelCentered(cx, qrY, lay, qr, pageURL)
		urlY := qrY + lay.ThumbSize + scaleU32(lay.S, 12)
		drawUITextCentered(fonts.Regular, pageURL, cx, urlY, lay.FooterFS*0.9, theme.TextMuted)
	}
}

func drawSetupStepWithHighlight(fonts *menuUIFonts, cx, y int32, line, highlight string, fs float32, theme menuTheme) {
	idx := strings.Index(line, highlight)
	if idx < 0 {
		drawUITextCentered(fonts.Regular, line, cx, y, fs, theme.Text)
		return
	}
	prefix := line[:idx]
	suffix := line[idx+len(highlight):]
	wPrefix := measureUITextWidth(fonts.Regular, prefix, fs)
	wHi := measureUITextWidth(fonts.Medium, highlight, fs*1.05)
	wSuffix := measureUITextWidth(fonts.Regular, suffix, fs)
	total := wPrefix + wHi + wSuffix
	x := cx - int32(total/2)
	if prefix != "" {
		drawUIText(fonts.Regular, prefix, x, y, fs, theme.Text)
		x += int32(wPrefix)
	}
	drawUIText(fonts.Medium, highlight, x, y, fs*1.05, theme.Text)
	x += int32(wHi)
	if suffix != "" {
		drawUIText(fonts.Regular, suffix, x, y, fs, theme.Text)
	}
}

func drawUITextCentered(font rl.Font, text string, cx, y int32, fs float32, col rl.Color) {
	w := measureUITextWidth(font, text, fs)
	drawUIText(font, text, cx-int32(w/2), y, fs, col)
}
