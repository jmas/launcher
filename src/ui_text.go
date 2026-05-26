package main

import (
	_ "embed"
	"slices"
	"strings"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed fonts/Inter-Regular.ttf
var interTTF []byte

//go:embed fonts/Inter-Medium.ttf
var interMediumTTF []byte

//go:embed fonts/Inter-Bold.ttf
var interBoldTTF []byte

func fontCodepoints() []rune {
	seen := make(map[rune]struct{}, 800)
	addRange := func(lo, hi rune) {
		for r := lo; r <= hi; r++ {
			seen[r] = struct{}{}
		}
	}
	addRange(32, 126)
	addRange(0x00A0, 0x024F)
	addRange(0x0400, 0x04FF)
	addRange(0x2000, 0x206F) // punctuation: · → ‑ (Wi‑Fi) …
	addRange(0x2190, 0x21FF) // arrows: ↑ ↓ →
	addRange(0x2460, 0x2473) // ① … ⑳ (setup steps)
	for _, r := range []rune{'\u2013', '\u2014', '\u2026', '\u20AC'} {
		seen[r] = struct{}{}
	}
	out := make([]rune, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	slices.Sort(out)
	return out
}

func loadInterFont(ttf []byte, rasterPx int32) (font rl.Font, unload bool) {
	if len(ttf) == 0 {
		return rl.GetFontDefault(), false
	}
	if rasterPx < 32 {
		rasterPx = 32
	}
	if rasterPx > 256 {
		rasterPx = 256
	}
	f := rl.LoadFontFromMemory(".ttf", ttf, rasterPx, fontCodepoints())
	if !rl.IsFontValid(f) {
		return rl.GetFontDefault(), false
	}
	rl.SetTextureFilter(f.Texture, rl.FilterBilinear)
	return f, true
}

// menuUIFonts — Regular для списку; Title (Inter Bold) для заголовка плейлиста.
type menuUIFonts struct {
	Regular    rl.Font
	Medium     rl.Font
	Title      rl.Font
	unloadReg  bool
	unloadMed  bool
	unloadBold bool
}

func (m *menuUIFonts) unload() {
	if m.unloadBold {
		rl.UnloadFont(m.Title)
		m.unloadBold = false
	}
	if m.unloadMed {
		rl.UnloadFont(m.Medium)
		m.unloadMed = false
	}
	if m.unloadReg {
		rl.UnloadFont(m.Regular)
		m.unloadReg = false
	}
}

func (m *menuUIFonts) load(rasterPx int32) {
	m.unload()
	m.Regular, m.unloadReg = loadInterFont(interTTF, rasterPx)
	m.Medium = m.Regular
	m.Title = m.Regular
	if len(interMediumTTF) > 0 {
		med, ok := loadInterFont(interMediumTTF, rasterPx)
		if ok {
			m.Medium = med
			m.unloadMed = true
		}
	}
	if len(interBoldTTF) == 0 {
		return
	}
	bold, ok := loadInterFont(interBoldTTF, rasterPx)
	if !ok {
		return
	}
	m.Title = bold
	m.unloadBold = true
}

func drawUIText(font rl.Font, text string, x, y int32, fontSize float32, col rl.Color) {
	drawUITextSoftShadow(font, text, x, y, fontSize)
	pos := rl.NewVector2(float32(x), float32(y))
	rl.DrawTextEx(font, text, pos, fontSize, uiTextSpacing, col)
}

func drawUITextSoftShadow(font rl.Font, text string, x, y int32, fontSize float32) {
	tap := rl.NewColor(0, 0, 0, uiTextShadowTapAlpha)
	for _, o := range uiTextShadowOffsets {
		rl.DrawTextEx(font, text, rl.NewVector2(float32(x+o[0]), float32(y+o[1])), fontSize, uiTextSpacing, tap)
	}
}

func approxWrapCols(font rl.Font, screenW, margin int32, fontSize float32) int {
	w := rl.MeasureTextEx(font, "W", fontSize, 1).X
	if w < 3 {
		w = 8
	}
	avail := float32(screenW - 2*margin)
	if avail < 80 {
		avail = 80
	}
	return max(16, int(avail/w))
}

const menuItemRunePreCap = 1200

const uiTextSpacing float32 = 1

const (
	uiTextShadowRadius int32 = 1
	uiTextShadowBiasX  int32 = 0
	uiTextShadowBiasY  int32 = 1
	uiTextShadowTapAlpha byte = 16
)

var uiTextShadowOffsets = buildUITextShadowOffsets(uiTextShadowRadius, uiTextShadowBiasX, uiTextShadowBiasY)

func buildUITextShadowOffsets(radius, biasX, biasY int32) [][2]int32 {
	var out [][2]int32
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			if dx*dx+dy*dy > radius*radius {
				continue
			}
			out = append(out, [2]int32{dx + biasX, dy + biasY})
		}
	}
	return out
}

func truncateUITextToWidth(font rl.Font, text string, fontSize, maxWidth float32) string {
	if maxWidth <= 8 {
		return "…"
	}
	if rl.MeasureTextEx(font, text, fontSize, uiTextSpacing).X <= maxWidth {
		return text
	}
	const ell = "…"
	ellW := rl.MeasureTextEx(font, ell, fontSize, uiTextSpacing).X
	if ellW >= maxWidth {
		return ell
	}
	budget := maxWidth - ellW
	runes := []rune(text)
	if len(runes) == 0 {
		return ell
	}
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		sub := string(runes[:mid])
		if rl.MeasureTextEx(font, sub, fontSize, uiTextSpacing).X <= budget {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo == 0 {
		return ell
	}
	return string(runes[:lo]) + ell
}

func measureUITextWidth(font rl.Font, text string, fontSize float32) float32 {
	if text == "" {
		return 0
	}
	return rl.MeasureTextEx(font, text, fontSize, uiTextSpacing).X
}

func wrapUITextToWidth(font rl.Font, text string, fontSize, maxWidth float32, maxLines int) []string {
	text = strings.TrimSpace(text)
	if text == "" || maxWidth <= 8 {
		return nil
	}
	var out []string
	for _, para := range strings.Split(text, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		for _, line := range wrapUITextParagraph(font, para, fontSize, maxWidth) {
			out = append(out, line)
			if maxLines > 0 && len(out) >= maxLines {
				out[maxLines-1] = truncateUITextToWidth(font, out[maxLines-1], fontSize, maxWidth)
				return out
			}
		}
	}
	return out
}

func wrapUITextParagraph(font rl.Font, para string, fontSize, maxWidth float32) []string {
	if measureUITextWidth(font, para, fontSize) <= maxWidth {
		return []string{para}
	}
	words := strings.Fields(para)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		lines = append(lines, cur.String())
		cur.Reset()
	}
	for _, word := range words {
		trial := word
		if cur.Len() > 0 {
			trial = cur.String() + " " + word
		}
		if measureUITextWidth(font, trial, fontSize) <= maxWidth {
			if cur.Len() > 0 {
				cur.WriteByte(' ')
			}
			cur.WriteString(word)
			continue
		}
		flush()
		if measureUITextWidth(font, word, fontSize) <= maxWidth {
			cur.WriteString(word)
			continue
		}
		lines = append(lines, breakUITextLongWord(font, word, fontSize, maxWidth)...)
	}
	flush()
	return lines
}

func breakUITextLongWord(font rl.Font, word string, fontSize, maxWidth float32) []string {
	runes := []rune(word)
	if len(runes) == 0 {
		return nil
	}
	var lines []string
	for len(runes) > 0 {
		if measureUITextWidth(font, string(runes), fontSize) <= maxWidth {
			lines = append(lines, string(runes))
			break
		}
		lo, hi := 1, len(runes)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if measureUITextWidth(font, string(runes[:mid]), fontSize) <= maxWidth {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		if lo < 1 {
			lo = 1
		}
		lines = append(lines, string(runes[:lo]))
		runes = runes[lo:]
	}
	return lines
}

func shortLabel(s string, maxRunes int) string {
	const ellipsis = "…"
	el := []rune(ellipsis)
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes <= len(el) {
		return ellipsis
	}
	return string(r[:maxRunes-len(el)]) + ellipsis
}

func wrapBannerLines(s string, maxRunes, maxLines int) []string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) == 0 {
		return nil
	}
	var out []string
	for line := 0; line < maxLines && len(r) > 0; line++ {
		if line == maxLines-1 && len(r) > maxRunes {
			out = append(out, string(r[:maxRunes-1])+"…")
			break
		}
		t := min(maxRunes, len(r))
		out = append(out, string(r[:t]))
		r = r[t:]
	}
	return out
}

// menuItemTitleForDraw returns title truncated for layout measurement.
func menuItemTitleForDraw(title string) string {
	if utf8.RuneCountInString(title) > menuItemRunePreCap {
		title = shortLabel(title, menuItemRunePreCap)
	}
	return title
}
