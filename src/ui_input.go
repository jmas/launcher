package main

import (
	"fmt"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// menuInputKind — уніфіковані жести меню (одна точка опитування клавіатури).
type menuInputKind int

const (
	menuInputNone menuInputKind = iota
	menuInputUp
	menuInputDown
	menuInputCancel  // Esc; ← (утрим.)
	menuInputConfirm // Enter, KpEnter; → (утрим.)
)

// menuActionHoldDuration — ←/→ спрацьовують лише після утримання (захист від D-pad).
const menuActionHoldDuration = 0.45

type menuInputEvent struct {
	Kind menuInputKind
}

// menuDigitPickDelay — пауза після останньої цифри перед переходом до пункту (1…11…).
const menuDigitPickDelay = 0.65

type menuDigitPick struct {
	buf      string
	deadline float64 // rl.GetTime(); 0 — буфер порожній
}

func (d *menuDigitPick) active() bool {
	return d.buf != ""
}

func (d *menuDigitPick) reset() {
	d.buf = ""
	d.deadline = 0
}

func digitPickMaxLen(itemCount int) int {
	if itemCount < 1 {
		return 1
	}
	return len(strconv.Itoa(itemCount))
}

func pollDigitKeyPressed() (byte, bool) {
	for d := int32(0); d <= 9; d++ {
		if rl.IsKeyPressed(rl.KeyZero+d) || rl.IsKeyPressed(rl.KeyKp0+d) {
			return byte('0' + d), true
		}
	}
	return 0, false
}

func (d *menuDigitPick) pushDigit(ch byte, itemCount int) {
	maxLen := digitPickMaxLen(itemCount)
	if maxLen < 1 {
		maxLen = 1
	}
	d.buf += string(ch)
	if len(d.buf) > maxLen {
		d.buf = d.buf[len(d.buf)-maxLen:]
	}
	d.deadline = rl.GetTime() + menuDigitPickDelay
}

// tick повертає 1-based номер пункту, коли таймер вийшов.
func (d *menuDigitPick) tick() (itemNum int, ready bool) {
	if d.buf == "" || d.deadline == 0 {
		return 0, false
	}
	if rl.GetTime() < d.deadline {
		return 0, false
	}
	num, err := strconv.Atoi(d.buf)
	d.reset()
	if err != nil || num <= 0 {
		return 0, false
	}
	return num, true
}

// flush застосовує буфер негайно (напр. Enter до закінчення затримки).
func (d *menuDigitPick) flush() (itemNum int, ok bool) {
	if d.buf == "" {
		return 0, false
	}
	num, err := strconv.Atoi(d.buf)
	d.reset()
	if err != nil || num <= 0 {
		return 0, false
	}
	return num, true
}

func applyDigitPick(st *launcherState, itemCount, itemNum int, ui uiStrings) {
	if itemNum < 1 || itemNum > itemCount {
		tpl := ui.DigitItemNotFoundFmt
		st.Banner = fmt.Sprintf(tpl, itemNum, itemCount)
		return
	}
	st.Banner = ""
	st.Sel = itemNum - 1
}

func keyPressedOrRepeat(k int32) bool {
	return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k)
}

func setLauncherConfigFlags() {
	flags := uint32(rl.FlagMsaa4xHint | rl.FlagWindowAlwaysRun)
	if !launcherWindowedFromEnv() {
		flags |= rl.FlagFullscreenMode
	}
	rl.SetConfigFlags(flags)
}

func initLauncherWindow(title string) {
	w, h := launcherInitWindowSize()
	rl.InitWindow(w, h, title)
	// Esc не закриває вікно — лише menuInputCancel у нашому UI.
	rl.SetExitKey(0)
	rl.SetTargetFPS(menuTargetFPS())
}

func menuBackKeyDown() bool {
	return rl.IsKeyDown(rl.KeyEscape) || rl.IsKeyDown(rl.KeyLeft)
}

func menuConfirmKeyDown() bool {
	return rl.IsKeyDown(rl.KeyEnter) || rl.IsKeyDown(rl.KeyKpEnter) || rl.IsKeyDown(rl.KeyRight)
}

func menuConfirmKeyPressed() bool {
	return rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter)
}

func menuUpKeyDown() bool {
	return rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyKp8)
}

func menuDownKeyDown() bool {
	return rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyKp2)
}

func menuRefreshChordDown() bool {
	return menuUpKeyDown() && menuDownKeyDown()
}

// menuRefreshChordJustPressed — один спрацювання на утримання ↑ і ↓ разом.
func menuRefreshChordJustPressed(wasDown *bool) bool {
	down := menuRefreshChordDown()
	just := down && !*wasDown
	*wasDown = down
	return just
}

func menuGestureKeysDown() bool {
	return menuConfirmKeyDown() || menuBackKeyDown() || menuUpKeyDown() || menuDownKeyDown()
}

type menuSideHold struct {
	start float64
	fired bool
}

type menuActionKeyHold struct {
	left  menuSideHold
	right menuSideHold
}

func (h *menuActionKeyHold) reset() {
	h.left = menuSideHold{}
	h.right = menuSideHold{}
}

func tickMenuSideHold(side *menuSideHold, down bool, now, holdDur float64) bool {
	if !down {
		*side = menuSideHold{}
		return false
	}
	if side.start == 0 {
		side.start = now
	}
	if !side.fired && now-side.start >= holdDur {
		side.fired = true
		return true
	}
	return false
}

func (h *menuActionKeyHold) pollLeftRight(suppress bool) menuInputKind {
	if suppress {
		h.reset()
		return menuInputNone
	}
	now := rl.GetTime()
	if tickMenuSideHold(&h.left, rl.IsKeyDown(rl.KeyLeft), now, menuActionHoldDuration) {
		return menuInputCancel
	}
	if tickMenuSideHold(&h.right, rl.IsKeyDown(rl.KeyRight), now, menuActionHoldDuration) {
		return menuInputConfirm
	}
	return menuInputNone
}

// pollMenuInput — cancel/confirm завжди; ↑/↓ і цифри лише якщо allowList.
func pollMenuInput(allowList bool, hold *menuActionKeyHold) menuInputEvent {
	if rl.IsKeyPressed(rl.KeyEscape) {
		return menuInputEvent{Kind: menuInputCancel}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		return menuInputEvent{Kind: menuInputConfirm}
	}
	if hold != nil {
		if kind := hold.pollLeftRight(menuRefreshChordDown()); kind != menuInputNone {
			return menuInputEvent{Kind: kind}
		}
	}
	if !allowList {
		return menuInputEvent{Kind: menuInputNone}
	}
	if menuRefreshChordDown() {
		return menuInputEvent{Kind: menuInputNone}
	}
	if keyPressedOrRepeat(rl.KeyUp) || keyPressedOrRepeat(rl.KeyKp8) {
		return menuInputEvent{Kind: menuInputUp}
	}
	if keyPressedOrRepeat(rl.KeyDown) || keyPressedOrRepeat(rl.KeyKp2) {
		return menuInputEvent{Kind: menuInputDown}
	}
	return menuInputEvent{Kind: menuInputNone}
}

// dispatchMenuInput застосовує подію згідно з режимом UI; (action, navTarget, returnFromLoop).
func dispatchMenuInput(
	st *launcherState,
	in menuInputEvent,
	mode menuUIMode,
	canNavBack bool,
	items []menuItem,
	n int,
	ui uiStrings,
) (action menuAction, navTarget string, returnLoop bool) {
	switch in.Kind {
	case menuInputNone:
		return 0, "", false
	case menuInputUp:
		if mode != menuUIModeBrowse {
			return 0, "", false
		}
		st.digitPick.reset()
		st.Banner = ""
		st.Sel--
		if st.Sel < 0 {
			st.Sel = n - 1
		}
		return 0, "", false
	case menuInputDown:
		if mode != menuUIModeBrowse {
			return 0, "", false
		}
		st.digitPick.reset()
		st.Banner = ""
		st.Sel++
		if st.Sel >= n {
			st.Sel = 0
		}
		return 0, "", false
	case menuInputCancel:
		st.digitPick.reset()
		switch mode {
		case menuUIModeErrorAlert:
			st.closeErrorAlert()
			return 0, "", false
		case menuUIModeQuitConfirm:
			st.closeQuitConfirm()
			return 0, "", false
		case menuUIModeBrowse:
			if st.Banner != "" {
				st.Banner = ""
				return 0, "", false
			}
			if canNavBack {
				return menuActionBack, "", true
			}
			if quitAllowedFromEnv() {
				st.openQuitConfirm()
			}
			return 0, "", false
		}
	case menuInputConfirm:
		switch mode {
		case menuUIModeErrorAlert:
			st.closeErrorAlert()
			return 0, "", false
		case menuUIModeQuitConfirm:
			if quitAllowedFromEnv() {
				return menuActionQuit, "", true
			}
			st.closeQuitConfirm()
			return 0, "", false
		case menuUIModeBrowse:
			if num, ok := st.digitPick.flush(); ok {
				applyDigitPick(st, n, num, ui)
				return 0, "", false
			}
			if st.Banner != "" {
				st.Banner = ""
				return 0, "", false
			}
			link := strings.TrimSpace(items[st.Sel].URL)
			if link == "" {
				st.Banner = ui.EmptyURL
				return 0, "", false
			}
			return menuActionOpenLink, link, true
		}
	}
	return 0, "", false
}
