//go:build unix || windows

package main

import (
	"strings"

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
func menuLoop(menu *menuConfig, menuSource string, icons *menuIcons, backdrop *menuBackdrop, st *launcherState, canNavBack, canNavHome bool, fonts *menuUIFonts, ui uiStrings, reloadFont func(), remote *remoteserver.Server, qr *qrPanel) (action menuAction, navTarget string) {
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
			remote.PublishMenu(menuViewForRemote(menu, menuSource, st, canNavBack, canNavHome))
			select {
			case playURL := <-remote.PlayRequests():
				return menuActionPlayURL, playURL
			case navReq := <-remote.NavRequests():
				if act, target, handled := dispatchRemoteNav(navReq, st, items, n, canNavBack, canNavHome, ui); handled {
					remote.PublishMenu(menuViewForRemote(menu, menuSource, st, canNavBack, canNavHome))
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
		_ = remoteReserve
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

		scrollStep := lay.RowStride * 3
		st.syncActionKeyLatch()

		if st.listInputEnabled() {
			if digit, ok := pollDigitKeyPressed(); ok {
				playUIPopSound()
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
				playUIPopSound()
				st.digitPick.reset()
				st.latchActionKeysUntilRelease()
				return menuActionRefresh, ""
			}
		}
		if !st.actionKeysLatch {
			in := pollMenuInput(st.listInputEnabled(), &st.actionKeyHold)
			if in.Kind != menuInputNone {
				playUIPopSound()
			}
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
				playUIPopSound()
				st.digitPick.reset()
				st.ListScroll -= scrollStep
			}
			if rl.IsKeyPressed(rl.KeyPageDown) {
				playUIPopSound()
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
		backdrop.Poll(menuSource, menu.bgImageRef())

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
		rl.BeginDrawing()
		(&menuScreenPaint{
			Menu:       menu,
			MenuSource: menuSource,
			Icons:      icons,
			Backdrop:   backdrop,
			St:         st,
			Fonts:      fonts,
			UI:         ui,
			Remote:     remote,
			QR:         qr,
		}).Draw()
		rl.EndDrawing()
	}
	return menuActionQuit, ""
}
