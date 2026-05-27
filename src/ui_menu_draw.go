//go:build unix || windows

package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"launcher-test/src/remoteserver"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// menuScreenPaint draws one menu frame (caller wraps BeginDrawing/EndDrawing).
type menuScreenPaint struct {
	Menu       *menuConfig
	MenuSource string
	Icons      *menuIcons
	Backdrop   *menuBackdrop
	St         *launcherState
	Fonts      *menuUIFonts
	UI         uiStrings
	Remote     *remoteserver.Server
	QR         *qrPanel
	SkipModals bool
}

func (p *menuScreenPaint) Draw() {
	menu := p.Menu
	st := p.St
	items := menu.Items
	n := len(items)
	if n == 0 {
		p.drawEmptyShell()
		return
	}
	if st.Sel >= n {
		st.Sel = n - 1
	}
	if st.Sel < 0 {
		st.Sel = 0
	}
	if st.ListScroll < 0 {
		st.ListScroll = 0
	}

	sw, sh := screenSize()
	f := p.Fonts.Regular
	itemTitleFont := p.Fonts.Medium
	titleFont := p.Fonts.Title
	lay := menuLayoutForScreen(sw, sh)
	ui := p.UI

	cols := approxWrapCols(f, sw, lay.M, lay.BannerFS)
	if cols < lay.ColsMin {
		cols = lay.ColsMin
	}

	headerY := lay.M
	listX := lay.M
	listW := sw - 2*lay.M - lay.ScrollBarW - lay.ScrollPad
	scrollTrackX := listX + listW + lay.ScrollPad
	scrollRightX := scrollTrackX + lay.ScrollBarW
	// Match the standard horizontal gap between icon and text columns.
	headerGap := lay.ColGap
	qrSize := lay.ThumbSize
	qrVisible := menuHeaderQRVisible(p.Remote, p.QR, lay)
	rightInset := int32(0)
	clockRight := scrollRightX
	if qrVisible {
		rightInset += qrSize + headerGap
		clockRight = scrollRightX - qrSize - headerGap
	}
	dateLine, timeLine := headerClockFormat(primaryLangFromEnv(), ui, time.Now())
	clockTimeFS := scaleF32(lay.S, 19)
	if clockTimeFS < lay.SubtitleFS {
		clockTimeFS = lay.SubtitleFS
	}
	clockW := measureUITextWidth(f, dateLine, lay.SubtitleFS)
	if w := measureUITextWidth(f, timeLine, clockTimeFS); w > clockW {
		clockW = w
	}
	rightInset += int32(clockW) + headerGap
	thumbX := listX + lay.IdxW + lay.ColGap
	maxThumbW := lay.ThumbSize
	for _, it := range items {
		w, _ := iconThumbDimensions(lay, menuItemIconAspect(menu, it))
		if w > maxThumbW {
			maxThumbW = w
		}
	}
	textX := thumbX + maxThumbW + lay.ColGap
	textW := listW - (textX - listX)
	if textW < 40 {
		textW = 40
	}
	headerTextW := textW - rightInset
	if headerTextW < 40 {
		headerTextW = 40
	}
	footerTextY := sh - lay.M - lay.FooterBottomPad - int32(lay.FooterFS*0.95)
	footerTop := footerTextY - lay.FooterSepGap - lay.ListFooterGap
	bannerH := int32(0)
	if st.Banner != "" {
		bannerH += int32(len(wrapBannerLines(st.Banner, cols, 3)))*lay.BanStep + lay.BanStep
	}
	listY := headerY + lay.HeaderBlockH + bannerH + lay.HeaderListGap
	listH := footerTop - listY
	if listH < lay.RowH {
		listH = lay.RowH
	}
	contentH := listContentHeight(n, lay)
	maxScroll := contentH - listH
	if maxScroll < 0 {
		maxScroll = 0
	}
	st.ListScroll = clampScroll(st.ListScroll, maxScroll)

	firstVis := int(st.ListScroll / lay.RowStride)
	if firstVis < 0 {
		firstVis = 0
	}
	lastVis := firstVis + int(listH/lay.RowStride) + 2
	if lastVis >= n {
		lastVis = n - 1
	}
	p.Icons.Poll(*menu, p.MenuSource, lay, firstVis, lastVis)
	p.Backdrop.Poll(p.MenuSource, menu.bgImageRef())

	dt := menuFrameDT()
	targetY := float32(listRowTop(listY, lay, st.Sel, st.ListScroll))
	if !st.Anim.Init {
		st.Anim.HighlightY = targetY
		st.Anim.Init = true
	}
	st.Anim.HighlightY = lerpF32(st.Anim.HighlightY, targetY, min(1, 18*dt))
	if st.Sel != st.Anim.LastSel {
		st.Anim.SelPulse = 0
		st.Anim.LastSel = st.Sel
	}
	st.Anim.SelPulse = lerpF32(st.Anim.SelPulse, 1, min(1, 14*dt))
	pulse := smoothStepF32(st.Anim.SelPulse)
	theme := menu.Theme()

	rl.ClearBackground(theme.BG)
	drawMenuBackdropCover(p.Backdrop, menu, sw, sh, dt)

	titleText := strings.TrimSpace(menu.Title)
	if titleText == "" {
		titleText = ui.WindowTitle
	}
	titleText = truncateUITextToWidth(titleFont, titleText, lay.TitleFS, float32(headerTextW))
	countPart := fmt.Sprintf(ui.ItemCountFmt, st.Sel+1, n)
	headerSub := strings.TrimSpace(menu.Subtitle)
	secondLine := countPart
	if headerSub != "" {
		secondLine = headerSub + " · " + countPart
	}
	countLine := truncateUITextToWidth(f, secondLine, lay.SubtitleFS, float32(headerTextW))
	headerRowY := headerY + scaleU32(lay.S, 18)
	hdrSize := lay.ThumbSize
	hdrX := thumbX + maxThumbW - hdrSize
	thumbY := headerRowY + (lay.RowH-hdrSize)/2
	hdrBorder, hdrBorderPx := iconBorderForTheme(theme, false, 0, lay.S)
	drawRoundedIcon(hdrX, thumbY, hdrSize, hdrSize, RoundedIconOpts{
		Tex:         p.Icons.Title,
		HaveTex:     p.Icons.TitleOK,
		Placeholder: placeholderPosterColor(theme.BG),
		Border:      hdrBorder,
		BorderPx:    hdrBorderPx,
	})
	headerTextH := int32(lay.TitleFS) + lay.TextGap + int32(lay.SubtitleFS)
	headerTextY := headerRowY + (lay.RowH-headerTextH)/2
	if headerTextY < headerRowY {
		headerTextY = headerRowY
	}
	drawUIText(titleFont, titleText, textX, headerTextY, lay.TitleFS, theme.Text)
	drawUIText(f, countLine, textX, headerTextY+int32(lay.TitleFS)+lay.TextGap, lay.SubtitleFS, theme.TextMuted)
	drawMenuHeaderClock(f, clockRight, headerRowY, lay, dateLine, timeLine, clockTimeFS, theme.Text, theme.TextMuted)

	if qrVisible {
		drawRemoteQRPanel(headerRowY, scrollRightX, lay, p.QR, p.Remote.BaseURL())
	}

	yBan := headerY + lay.HeaderBlockH
	if st.Banner != "" {
		for _, line := range wrapBannerLines(st.Banner, cols, 3) {
			drawUIText(f, line, lay.M, yBan, lay.BannerFS, rl.NewColor(255, 160, 120, 255))
			yBan += lay.BanStep
		}
		drawUIText(f, ui.AlertDismiss, lay.M, yBan, lay.DismissFS, rl.NewColor(160, 140, 120, 255))
	}

	rl.BeginScissorMode(listX, listY, listW, listH)
	hy := int32(st.Anim.HighlightY + 0.5)
	rowBg := theme.RowActive
	baseA := float32(rowBg.A)
	rowBg.A = uint8(lerpF32(baseA*0.88, baseA, pulse))
	rowCorner := min(lay.CornerPx, lay.RowH/3)
	drawRectRoundedXYWH(listX, hy, listW, lay.RowH, rowCorner, rowBg)

	for i := 0; i < n; i++ {
		rowY := listRowTop(listY, lay, i, st.ListScroll)
		if rowY+lay.RowH < listY || rowY > listY+listH {
			continue
		}
		it := items[i]
		itemAspect := p.Icons.ItemAspect(i)
		thumbW, thumbH := iconThumbDimensions(lay, itemAspect)
		thumbY := rowY + (lay.RowH-thumbH)/2
		rowTextX := thumbX + thumbW + lay.ColGap

		idx := fmt.Sprintf("%d", i+1)
		iw := rl.MeasureTextEx(f, idx, lay.IdxFS, 1).X
		idxX := listX + lay.IdxW - int32(iw) - scaleU32(lay.S, 4)
		idxY := rowY + (lay.RowH-int32(lay.IdxFS))/2
		idxCol := theme.TextMuted
		if i == st.Sel {
			idxCol = theme.Text
		}
		drawUIText(f, idx, idxX, idxY, lay.IdxFS, idxCol)

		borderCol, borderPx := iconBorderForTheme(theme, i == st.Sel, pulse, lay.S)
		drawRoundedIcon(thumbX, thumbY, thumbW, thumbH, RoundedIconOpts{
			Tex:         p.Icons.Items[i],
			HaveTex:     p.Icons.ItemsOK[i],
			Placeholder: placeholderPosterColor(theme.BG),
			Dim:         i != st.Sel,
			DimColor:    theme.TextDim,
			Border:      borderCol,
			BorderPx:    borderPx,
		})

		rowTextW := listW - (rowTextX - listX)
		if rowTextW < 1 {
			rowTextW = 1
		}
		itemTitle := truncateUITextToWidth(itemTitleFont, menuItemTitleForDraw(it.Title), lay.TitleFS, float32(rowTextW))
		sub := strings.TrimSpace(it.Subtitle)
		blockH := int32(lay.TitleFS)
		if sub != "" {
			if utf8.RuneCountInString(sub) > 80 {
				sub = shortLabel(sub, 80)
			}
			sub = truncateUITextToWidth(f, sub, lay.SubtitleFS, float32(textW))
			blockH += int32(lay.SubtitleFS) + lay.TextGap
		}
		textBlockY := rowY + (lay.RowH-blockH)/2
		if textBlockY < rowY {
			textBlockY = rowY
		}
		drawUIText(itemTitleFont, itemTitle, rowTextX, textBlockY, lay.TitleFS, theme.Text)
		if sub != "" {
			drawUIText(f, sub, rowTextX, textBlockY+int32(lay.TitleFS)+lay.TextGap, lay.SubtitleFS, theme.TextMuted)
		}
	}
	rl.EndScissorMode()

	drawScrollBar(scrollTrackX, listY, listH, lay.ScrollBarW, st.ListScroll, maxScroll, theme.ScrollTrack, theme.ScrollThumb, lay.CornerPx)

	drawMenuFooter(p, f, lay, theme, ui, footerTextY)

	if p.SkipModals {
		return
	}

	switch st.Mode {
	case menuUIModeQuitConfirm:
		drawModalDialog(sw, sh, lay, theme, modalDialog{
			Title:        ui.QuitConfirmMsg,
			TitleFont:    titleFont,
			TitleSize:    lay.TitleFS,
			Subtitle:     ui.QuitConfirmHint,
			SubtitleFont: f,
			SubtitleSize: lay.SubtitleFS,
		}, modalDialogBox{})
	case menuUIModeErrorAlert:
		title := st.AlertTitle
		if title == "" {
			title = ui.AlertTitle
		}
		drawModalDialog(sw, sh, lay, theme, modalDialog{
			Title:         title,
			TitleFont:     titleFont,
			TitleSize:     lay.TitleFS,
			Subtitle:      ui.AlertDismiss,
			SubtitleFont:  f,
			SubtitleSize:  lay.DismissFS,
			SubtitleColor: theme.Footer,
			BodyLines:     st.errorAlertBodyLines(),
			BodyFont:      f,
			BodySize:      lay.BannerFS,
			BodyColor:     rl.NewColor(255, 160, 120, 255),
		}, modalDialogBox{MaxWidth: scaleU32(lay.S, 560)})
	}
}

func drawMenuFooter(p *menuScreenPaint, f rl.Font, lay menuLayout, theme menuTheme, ui uiStrings, footerTextY int32) {
	st := p.St
	if p.SkipModals {
		drawUIText(f, ui.MenuHelpline, lay.M, footerTextY, lay.FooterFS, theme.Footer)
		return
	}
	switch st.Mode {
	case menuUIModeQuitConfirm, menuUIModeErrorAlert:
		return
	default:
		if st.digitPick.active() {
			drawUIText(f, fmt.Sprintf(ui.DigitPickFmt, st.digitPick.buf), lay.M, footerTextY, lay.FooterFS, theme.Text)
		} else {
			drawUIText(f, ui.MenuHelpline, lay.M, footerTextY, lay.FooterFS, theme.Footer)
		}
	}
}

func menuHeaderQRVisible(remote *remoteserver.Server, q *qrPanel, lay menuLayout) bool {
	if remote == nil || q == nil {
		return false
	}
	pageURL := strings.TrimSpace(remote.BaseURL())
	if pageURL == "" {
		return false
	}
	q.ensure(pageURL, int(lay.ThumbSize*2))
	return q.ok
}

func drawMenuHeaderClock(font rl.Font, alignRight, headerRowY int32, lay menuLayout, dateLine, timeLine string, timeFS float32, timeCol, dateCol rl.Color) {
	dateFS := lay.SubtitleFS
	dateW := measureUITextWidth(font, dateLine, dateFS)
	timeW := measureUITextWidth(font, timeLine, timeFS)
	blockH := int32(dateFS) + lay.TextGap + int32(timeFS)
	baseY := headerRowY + (lay.RowH-blockH)/2
	if baseY < headerRowY {
		baseY = headerRowY
	}
	drawUIText(font, dateLine, alignRight-int32(dateW), baseY, dateFS, dateCol)
	drawUIText(font, timeLine, alignRight-int32(timeW), baseY+int32(dateFS)+lay.TextGap, timeFS, timeCol)
}

func (p *menuScreenPaint) drawEmptyShell() {
	sw, sh := screenSize()
	lay := menuLayoutForScreen(sw, sh)
	theme := p.Menu.Theme()
	rl.ClearBackground(theme.BG)
	drawMenuBackdropCover(p.Backdrop, p.Menu, sw, sh, menuFrameDT())
	title := strings.TrimSpace(p.Menu.Title)
	if title == "" {
		title = p.UI.WindowTitle
	}
	drawUIText(p.Fonts.Title, title, lay.M, sh/2-scaleU32(lay.S, 24), lay.TitleFS, theme.Text)
}
