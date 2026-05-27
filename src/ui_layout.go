package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// screenSize returns clamped window dimensions for layout.
func screenSize() (sw, sh int32) {
	sw = int32(rl.GetScreenWidth())
	sh = int32(rl.GetScreenHeight())
	if sw < 320 {
		sw = 320
	}
	if sh < 200 {
		sh = 200
	}
	return sw, sh
}

func lerpF32(a, b, t float32) float32 {
	return a + (b-a)*t
}

func smoothStepF32(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func menuFrameDT() float32 {
	dt := rl.GetFrameTime()
	if dt <= 0 || dt > 0.1 {
		return 1 / float32(menuTargetFPS())
	}
	return dt
}

// uiScaleFactor — динамічний множник розмірів UI від minSide (перераховується щокадру в menuLoop).
func uiScaleFactor(minSide int32) float32 {
	if minSide < 200 {
		minSide = 200
	}
	ref := uiRefPixelsFromEnv()
	if ref < 320 {
		ref = 320
	}
	sc := float32(minSide) / float32(ref)
	sc *= uiUserScaleFromEnv()
	sc *= uiComfortBoost(minSide)
	if sc < uiScaleMinFromEnv() {
		sc = uiScaleMinFromEnv()
	}
	if max := uiScaleMaxFromEnv(); sc > max {
		sc = max
	}
	return sc
}

// interRasterBasePx — розмір гліфів у атласі Inter під поточний масштаб (запас для чіткості на великих ТБ; відображення — bilinear).
func interRasterBasePx(sw, sh int32) int32 {
	s := uiScaleFactor(min(sw, sh))
	// Не тягнемо весь uiScale в текстуру 1:1 — обмежуємо ріст атласу, кеглі все одно з s.
	atlasS := min(s, float32(5.5))
	px := int32(float32(48)*atlasS + 0.5)
	if px < 48 {
		px = 48
	}
	if cap := uiFontRasterMaxFromEnv(); px > cap {
		px = cap
	}
	// Крок 8 px — менше зайвих перезавантажень шрифту при зміні вікна.
	px = (px + 4) / 8 * 8
	if px < 48 {
		px = 48
	}
	return px
}

// menuLayout — плейлист: фіксований заголовок + прокручуваний список усіх пунктів.
type menuLayout struct {
	S float32

	M          int32
	RowH       int32 // висота рядка (ThumbSize + 2×ThumbPad)
	RowGap     int32 // між рядками
	RowStride  int32 // RowH + RowGap
	IdxW       int32 // колонка індексу / ▶
	ThumbSize  int32 // квадратна миниатюра пункту (ThumbW == ThumbH)
	ThumbPad   int32 // відступ миниатюри від верх/низ підсвітки рядка
	ColGap     int32 // між колонками
	TextGap    int32 // між заголовком і підзаголовком
	ScrollBarW int32
	ScrollPad  int32 // відступ треку скролбара від краю
	FooterH        int32 // висота блоку під списком (лінія + підказка)
	FooterBottomPad int32 // відступ підказки від низу екрана
	FooterSepGap   int32 // між лінією і текстом підказки
	ListFooterGap  int32 // між списком і лінією
	CornerPx       int32 // радіус заокруглення UI (px у масштабованих одиницях)

	TitleFS    float32 // назва відео в рядку / заголовок плейлиста
	SubtitleFS float32
	IdxFS      float32
	BannerFS   float32
	DismissFS  float32
	FooterFS   float32

	HeaderBlockH int32 // title + count + separator
	HeaderListGap int32 // додатковий вертикальний відступ між хедером і списком
	SepH         int32
	BanStep      int32
	ColsMin      int
}

func scaleU32(s float32, base int32) int32 {
	return int32(float32(base)*s + 0.5)
}

func scaleF32(s float32, base float32) float32 {
	return base * s
}

func menuLayoutForScreen(sw, sh int32) menuLayout {
	s := uiScaleFactor(min(sw, sh))
	thumbPad := scaleU32(s, 8)
	thumbSz := scaleU32(s, 72)
	minThumb := scaleU32(s, 40)
	if thumbSz < minThumb {
		thumbSz = minThumb
	}
	rowH := thumbSz + 2*thumbPad
	rowGap := scaleU32(s, 6)
	headerTopPad := scaleU32(s, 18)
	headerBottomPad := scaleU32(s, 14)
	headerBlock := headerTopPad + rowH + headerBottomPad
	// Default spacing between header icon and the first row icon is:
	//   gap = 2*ThumbPad + headerBottomPad
	// Double it by adding the same amount as extra padding before the list.
	headerListGap := 2*thumbPad + headerBottomPad
	return menuLayout{
		S: s,

		M:          scaleU32(s, 26),
		RowH:       rowH,
		RowGap:     rowGap,
		RowStride:  rowH + rowGap,
		IdxW:       scaleU32(s, 32),
		ThumbSize:  thumbSz,
		ThumbPad:   thumbPad,
		ColGap:     scaleU32(s, 14),
		TextGap:    scaleU32(s, 4),
		ScrollBarW: scaleU32(s, 6),
		ScrollPad:  scaleU32(s, 10),
		FooterH:         scaleU32(s, 28),
		FooterBottomPad: scaleU32(s, 2),
		FooterSepGap:    scaleU32(s, 8),
		ListFooterGap:   scaleU32(s, 10),
		CornerPx:       scaleU32(s, 8),

		TitleFS:    scaleF32(s, 21),
		SubtitleFS: scaleF32(s, 17),
		IdxFS:      scaleF32(s, 18),
		BannerFS:   scaleF32(s, 17),
		DismissFS:  scaleF32(s, 15),
		FooterFS:   scaleF32(s, 14),

		HeaderBlockH: headerBlock,
		HeaderListGap: headerListGap,
		SepH:         scaleU32(s, 1),
		BanStep:      scaleU32(s, 22),
		ColsMin:      max(16, int(float32(32)*s+0.5)),
	}
}
func listContentHeight(n int, lay menuLayout) int32 {
	if n <= 0 {
		return 0
	}
	return int32(n)*lay.RowStride - lay.RowGap
}

func listRowTop(listY int32, lay menuLayout, index int, scroll int32) int32 {
	return listY + int32(index)*lay.RowStride - scroll
}

func clampScroll(scroll, maxScroll int32) int32 {
	if scroll < 0 {
		return 0
	}
	if scroll > maxScroll {
		return maxScroll
	}
	return scroll
}

func ensureSelVisible(st *launcherState, lay menuLayout, listY, viewportH int32, n int) {
	if n == 0 {
		return
	}
	contentH := listContentHeight(n, lay)
	maxScroll := contentH - viewportH
	if maxScroll < 0 {
		maxScroll = 0
	}
	st.ListScroll = clampScroll(st.ListScroll, maxScroll)

	rowTop := int32(st.Sel) * lay.RowStride
	rowBottom := rowTop + lay.RowH
	viewTop := st.ListScroll
	viewBottom := st.ListScroll + viewportH
	if rowTop < viewTop {
		st.ListScroll = rowTop
	} else if rowBottom > viewBottom {
		st.ListScroll = rowBottom - viewportH
	}
	st.ListScroll = clampScroll(st.ListScroll, maxScroll)
}
