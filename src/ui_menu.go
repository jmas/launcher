//go:build unix || windows

package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
	"launcher-test/src/remoteserver"
)

func menuWindowTitle(menu *menuConfig, ui uiStrings) string {
	t := strings.TrimSpace(menu.Title)
	if t == "" {
		return ui.WindowTitle
	}
	return t
}

// menuLoop — дії menuAction*; OpenLink повертає url пункту для resolve/runner у main.
// st зберігає виділення й прокрутку на поточному рівні меню; банер очищується Up/Down або Enter.
func menuLoop(menu *menuConfig, menuSource string, icons *menuIcons, backdrop *menuBackdrop, st *launcherState, canNavBack bool, fonts *menuUIFonts, ui uiStrings, reloadFont func(), remote *remoteserver.Server, qr *qrPanel) (action menuAction, navTarget string) {
	items := menu.Items
	n := len(items)
	if n == 0 {
		if quitAllowedFromEnv() {
			return menuActionQuit, ""
		}
		for !rl.WindowShouldClose() || !quitAllowedFromEnv() {
			rl.PollInputEvents()
		}
		return menuActionQuit, ""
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

	if remote != nil {
		remote.SetMenuAvailable(true)
		defer remote.SetMenuAvailable(false)
	}

	for !rl.WindowShouldClose() || !quitAllowedFromEnv() {
		if remote != nil {
			remote.PublishMenu(menuViewForRemote(menu, menuSource, st, canNavBack))
			select {
			case playURL := <-remote.PlayRequests():
				return menuActionPlayURL, playURL
			case navReq := <-remote.NavRequests():
				if act, target, handled := dispatchRemoteNav(navReq, st, items, n, canNavBack, ui); handled {
					remote.PublishMenu(menuViewForRemote(menu, menuSource, st, canNavBack))
					return act, target
				}
			default:
			}
		}

		sw, sh := screenSize()

		if reloadFont != nil {
			reloadFont()
		}
		f := fonts.Regular
		itemTitleFont := fonts.Medium
		titleFont := fonts.Title

		lay := menuLayoutForScreen(sw, sh)

		cols := approxWrapCols(f, sw, lay.M, lay.BannerFS)
		if cols < lay.ColsMin {
			cols = lay.ColsMin
		}

		headerY := lay.M
		remoteReserve := int32(0)
		if remote != nil {
			remoteReserve, _ = remoteQRPanelSize(lay)
			if remoteReserve > sw/4 {
				remoteReserve = sw / 4
			}
		}
		listX := lay.M
		listW := sw - 2*lay.M - lay.ScrollBarW - lay.ScrollPad
		scrollTrackX := listX + listW + lay.ScrollPad
		scrollRightX := scrollTrackX + lay.ScrollBarW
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
		// Резерв лише під QR у заголовку; список пунктів — на всю ширину.
		headerTextW := textW - remoteReserve
		if headerTextW < 40 {
			headerTextW = 40
		}
		footerTextY := sh - lay.M - lay.FooterBottomPad - int32(lay.FooterFS*0.95)
		footerSepY := footerTextY - lay.FooterSepGap - lay.SepH
		footerTop := footerSepY - lay.ListFooterGap
		bannerH := int32(0)
		if st.Banner != "" {
			bannerH += int32(len(wrapBannerLines(st.Banner, cols, 3)))*lay.BanStep + lay.BanStep
		}
		listY := headerY + lay.HeaderBlockH + bannerH
		listH := footerTop - listY
		if listH < lay.RowH {
			listH = lay.RowH
		}
		contentH := listContentHeight(n, lay)
		maxScroll := contentH - listH
		if maxScroll < 0 {
			maxScroll = 0
		}

		scrollStep := lay.RowStride * 3
		st.syncActionKeyLatch()

		if st.listInputEnabled() {
			if digit, ok := pollDigitKeyPressed(); ok {
				st.digitPick.pushDigit(digit, n)
				st.Banner = ""
			}
			if num, ready := st.digitPick.tick(); ready {
				applyDigitPick(st, n, num, ui)
			}
		} else {
			st.digitPick.reset()
		}

		if st.Mode == menuUIModeBrowse && !st.actionKeysLatch {
			if menuRefreshChordJustPressed(&st.refreshChordHeld) {
				st.digitPick.reset()
				st.latchActionKeysUntilRelease()
				return menuActionRefresh, ""
			}
		}
		if !st.actionKeysLatch {
			in := pollMenuInput(st.listInputEnabled())
			if act, nav, ret := dispatchMenuInput(st, in, st.Mode, canNavBack, items, n, ui); ret {
				switch act {
				case menuActionQuit:
					return menuActionQuit, nav
				case menuActionBack:
					return menuActionBack, ""
				case menuActionOpenLink:
					return menuActionOpenLink, nav
				}
			}
		}
		if st.listInputEnabled() {
			wheel := rl.GetMouseWheelMoveV()
			if wheel.Y != 0 {
				st.digitPick.reset()
				st.ListScroll -= int32(wheel.Y * float32(lay.RowStride) * 2)
			}
			if rl.IsKeyPressed(rl.KeyPageUp) {
				st.digitPick.reset()
				st.ListScroll -= scrollStep
			}
			if rl.IsKeyPressed(rl.KeyPageDown) {
				st.digitPick.reset()
				st.ListScroll += scrollStep
			}
		}
		ensureSelVisible(st, lay, listY, listH, n)
		st.ListScroll = clampScroll(st.ListScroll, maxScroll)

		firstVis := int(st.ListScroll / lay.RowStride)
		if firstVis < 0 {
			firstVis = 0
		}
		lastVis := firstVis + int(listH/lay.RowStride) + 2
		if lastVis >= n {
			lastVis = n - 1
		}
		icons.Poll(*menu, menuSource, lay, firstVis, lastVis)
		backdrop.Poll(menuSource, menu.BackgroundImage)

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

		rl.BeginDrawing()
		rl.ClearBackground(theme.BG)
		if backdrop.OK {
			bgTint := rl.White
			bgTint.A = uint8(menu.backgroundImageOpacity() * 255)
			drawTextureCover(backdrop.Tex, sw, sh, bgTint, backdrop.zoomScale(dt))
		}

		// --- Заголовок плейлиста: та сама сітка, що в рядку списку (індекс / миниатюра / текст) ---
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
			Tex:         icons.Title,
			HaveTex:     icons.TitleOK,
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

		if remote != nil && qr != nil {
			drawRemoteQRPanel(headerRowY, scrollRightX, lay, qr, remote.BaseURL())
		}

		sepY := headerY + lay.HeaderBlockH - lay.SepH - scaleU32(lay.S, 8)
		sepH := max(lay.SepH, 1)
		sepCorner := min(lay.CornerPx, sepH*2)
		drawRectRoundedXYWH(lay.M, sepY, sw-2*lay.M, sepH, sepCorner, theme.Separator)

		// --- Банер помилки ---
		yBan := headerY + lay.HeaderBlockH
		if st.Banner != "" {
			for _, line := range wrapBannerLines(st.Banner, cols, 3) {
				drawUIText(f, line, lay.M, yBan, lay.BannerFS, rl.NewColor(255, 160, 120, 255))
				yBan += lay.BanStep
			}
			drawUIText(f, ui.AlertDismiss, lay.M, yBan, lay.DismissFS, rl.NewColor(160, 140, 120, 255))
		}

		// --- Усі пункти в області з обрізанням ---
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
			itemAspect := icons.ItemAspect(i)
			thumbW, thumbH := iconThumbDimensions(lay, itemAspect)
			thumbY := rowY + (lay.RowH-thumbH)/2
			rowTextX := thumbX + thumbW + lay.ColGap

			// Індекс (активний — зелений, інші — сірий)
			idx := fmt.Sprintf("%d", i+1)
			iw := rl.MeasureTextEx(f, idx, lay.IdxFS, 1).X
			idxX := listX + lay.IdxW - int32(iw) - scaleU32(lay.S, 4)
			idxY := rowY + (lay.RowH-int32(lay.IdxFS))/2
			idxCol := theme.TextMuted
			if i == st.Sel {
				idxCol = theme.Active
				idxCol.A = uint8(lerpF32(themeSelectedPulseAlphaMin(), 255, pulse))
			}
			drawUIText(f, idx, idxX, idxY, lay.IdxFS, idxCol)

			borderCol, borderPx := iconBorderForTheme(theme, i == st.Sel, pulse, lay.S)
			drawRoundedIcon(thumbX, thumbY, thumbW, thumbH, RoundedIconOpts{
				Tex:         icons.Items[i],
				HaveTex:     icons.ItemsOK[i],
				Placeholder: placeholderPosterColor(theme.BG),
				Dim:         i != st.Sel,
				DimColor:    theme.TextDim,
				Border:      borderCol,
				BorderPx:    borderPx,
			})

			// Текст: назва + підзаголовок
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
			titleCol := theme.TextDim
			if i == st.Sel {
				titleCol = theme.Active
				titleCol.A = uint8(lerpF32(themeSelectedPulseAlphaMin(), 255, pulse))
			}
			drawUIText(itemTitleFont, itemTitle, rowTextX, textBlockY, lay.TitleFS, titleCol)
			if sub != "" {
				drawUIText(f, sub, rowTextX, textBlockY+int32(lay.TitleFS)+lay.TextGap, lay.SubtitleFS, theme.TextMuted)
			}
		}
		rl.EndScissorMode()

		drawScrollBar(scrollTrackX, listY, listH, lay.ScrollBarW, st.ListScroll, maxScroll, theme.ScrollTrack, theme.ScrollThumb, lay.CornerPx)

		footSepH := max(lay.SepH, 1)
		footSepCorner := min(lay.CornerPx, footSepH*2)
		drawRectRoundedXYWH(lay.M, footerSepY, sw-2*lay.M, footSepH, footSepCorner, theme.Separator)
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
		default:
			if st.digitPick.active() {
				drawUIText(f, fmt.Sprintf(ui.DigitPickFmt, st.digitPick.buf), lay.M, footerTextY, lay.FooterFS, theme.Active)
			} else {
				drawUIText(f, ui.MenuHelpline, lay.M, footerTextY, lay.FooterFS, theme.Footer)
			}
		}
		rl.EndDrawing()
	}
	return menuActionQuit, ""
}
