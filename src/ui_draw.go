package main

import (
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	textureMaxDimForRounding = 640
	uiThumbnailCornerPercent = 18
	// Вужча смуга AA — інакше напівпрозорі кути «підсвічують» рамку і дуга виглядає товстішою за пряму.
	iconCornerFeatherPx float32 = 0.9
	// Більше сегментів — плавніші дуги (DrawRectangleRoundedLines дає зубчасті рамки).
	uiCornerSegments int32 = 32
)

// RoundedIconOpts — параметри drawRoundedIcon (текстура, плейсхолдер, рамка).
type RoundedIconOpts struct {
	Tex         rl.Texture2D
	HaveTex     bool
	Placeholder rl.Color
	Dim         bool
	DimColor    rl.Color
	Border      rl.Color
	BorderPx    int32 // 0 → scaledIconBorderPx(scale) усередині drawRoundedIcon
}

const iconBorderBasePx int32 = 1

// iconBorderForTheme — 1px (масштабовано) рамка: IconBorder або chrome при виділенні.
func iconBorderForTheme(t menuTheme, selected bool, pulse, scale float32) (rl.Color, int32) {
	px := scaledIconBorderPx(scale)
	if selected {
		c := colorAlpha(t.ChromeBase, 1)
		c.A = uint8(lerpF32(160, 255, pulse))
		return c, px
	}
	return t.IconBorder, px
}

func textureCornerRadiusPx(side int32) int32 {
	if side < 2 {
		return 2
	}
	r := side * uiThumbnailCornerPercent / 100
	if r < 2 {
		r = 2
	}
	maxR := side / 2
	if r > maxR {
		r = maxR
	}
	return r
}

// imageCropSquareCenter — center cover-crop to a square (e.g. 16:9 YouTube thumbs → square, no stretch).
func imageCropSquareCenter(img *rl.Image) {
	imageCropAspectCover(img, 1, 1)
}

// imageCropAspectCover center-crops image to target width:height (cover, no stretch).
func imageCropAspectCover(img *rl.Image, aspectW, aspectH float32) {
	if aspectW <= 0 || aspectH <= 0 {
		return
	}
	w, h := img.Width, img.Height
	if w <= 0 || h <= 0 {
		return
	}
	targetAR := aspectW / aspectH
	srcAR := float32(w) / float32(h)
	if srcAR > targetAR+0.0001 {
		newW := float32(h) * targetAR
		x := float32(w)/2 - newW/2
		rl.ImageCrop(img, rl.NewRectangle(x, 0, newW, float32(h)))
		return
	}
	if srcAR < targetAR-0.0001 {
		newH := float32(w) / targetAR
		y := float32(h)/2 - newH/2
		rl.ImageCrop(img, rl.NewRectangle(0, y, float32(w), newH))
	}
}

func squareTextureSourceRect(tex rl.Texture2D) rl.Rectangle {
	tw, th := tex.Width, tex.Height
	if tw <= 0 || th <= 0 {
		return rl.Rectangle{}
	}
	if tw == th {
		return rl.NewRectangle(0, 0, float32(tw), float32(th))
	}
	side := min(tw, th)
	x := (tw - side) / 2
	y := (th - side) / 2
	return rl.NewRectangle(float32(x), float32(y), float32(side), float32(side))
}

// drawScaledTextureSquare draws a square region using a center crop (never stretches rectangles).
func drawScaledTextureSquare(tex rl.Texture2D, x, y, size int32, tint rl.Color) {
	if size <= 0 || tex.Width <= 0 || tex.Height <= 0 {
		return
	}
	src := squareTextureSourceRect(tex)
	dst := rl.NewRectangle(float32(x), float32(y), float32(size), float32(size))
	rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, tint)
}

func iconBakeDimensions(bakeBase int32, aspect IconAspect) (outW, outH int32) {
	if bakeBase < 32 {
		bakeBase = 32
	}
	if bakeBase > textureMaxDimForRounding {
		bakeBase = textureMaxDimForRounding
	}
	if aspect.IsOriginal() {
		return bakeBase, bakeBase
	}
	if aspect.W >= aspect.H {
		outW = bakeBase
		outH = int32(float32(bakeBase)*aspect.H/aspect.W + 0.5)
	} else {
		outH = bakeBase
		outW = int32(float32(bakeBase)*aspect.W/aspect.H + 0.5)
	}
	if outW < 1 {
		outW = 1
	}
	if outH < 1 {
		outH = 1
	}
	return outW, outH
}

func imageScaleMaxEdge(img *rl.Image, maxEdge int32) {
	w, h := img.Width, img.Height
	if w <= 0 || h <= 0 || maxEdge <= 0 {
		return
	}
	if w <= maxEdge && h <= maxEdge {
		return
	}
	var nw, nh int32
	if w >= h {
		nw = maxEdge
		nh = int32(float32(h)*float32(maxEdge)/float32(w) + 0.5)
	} else {
		nh = maxEdge
		nw = int32(float32(w)*float32(maxEdge)/float32(h) + 0.5)
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	rl.ImageResize(img, nw, nh)
}

// prepareIconImageForAspect crops (cover), resizes, and rounds corners for menu icons.
func prepareIconImageForAspect(img *rl.Image, bakeBase int32, aspect IconAspect) {
	rl.ImageFormat(img, rl.UncompressedR8g8b8a8)
	if aspect.IsOriginal() {
		imageScaleMaxEdge(img, bakeBase)
	} else {
		imageCropAspectCover(img, aspect.W, aspect.H)
		outW, outH := iconBakeDimensions(bakeBase, aspect)
		if img.Width != outW || img.Height != outH {
			rl.ImageResize(img, outW, outH)
		}
	}
	r := textureCornerRadiusPx(min(img.Width, img.Height))
	imageApplyRoundedCorners(img, r)
}

func textureFromImageBytes(url string, data []byte, roundCorners bool, bakeSide int32) (rl.Texture2D, bool) {
	for _, ext := range imageExtsForURL(url) {
		img := rl.LoadImageFromMemory(ext, data, int32(len(data)))
		if !rl.IsImageValid(img) {
			continue
		}
		if roundCorners {
			prepareIconImageForAspect(img, bakeSide, IconAspectSquare())
		}
		tex := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		if rl.IsTextureValid(tex) {
			rl.SetTextureFilter(tex, rl.FilterBilinear)
			return tex, true
		}
		rl.UnloadTexture(tex)
	}
	return rl.Texture2D{}, false
}

func imageApplyRoundedCorners(img *rl.Image, r int32) {
	w := img.Width
	h := img.Height
	if !rl.IsImageValid(img) || w < 2 || h < 2 || r <= 0 {
		return
	}
	maxR := min(w, h) / 2
	if r > maxR {
		r = maxR
	}
	if r <= 0 {
		return
	}
	rf := float32(r)
	fadeCornerOutsideCircle(img, 0, 0, r, r, rf, rf, rf)
	fadeCornerOutsideCircle(img, w-r, 0, w, r, float32(w)-rf, rf, rf)
	fadeCornerOutsideCircle(img, 0, h-r, r, h, rf, float32(h)-rf, rf)
	fadeCornerOutsideCircle(img, w-r, h-r, w, h, float32(w)-rf, float32(h)-rf, rf)
}

func fadeCornerOutsideCircle(img *rl.Image, x0, y0, x1, y1 int32, cx, cy, radius float32) {
	if radius < 1 {
		return
	}
	// Вузька смуга AA на зовнішньому краї контенту; рамка малюється поверх кільця Ri…Ro.
	feather := iconCornerFeatherPx
	if feather > radius*0.15 {
		feather = radius * 0.15
	}
	if feather < 0.35 {
		feather = 0.35
	}
	for y := y0; y < y1; y++ {
		py := float32(y) + 0.5
		for x := x0; x < x1; x++ {
			px := float32(x) + 0.5
			dx := px - cx
			dy := py - cy
			dist := float32(math.Hypot(float64(dx), float64(dy)))
			if dist >= radius+feather {
				c := rl.GetImageColor(*img, x, y)
				c.A = 0
				rl.ImageDrawPixel(img, x, y, c)
				continue
			}
			if dist <= radius {
				continue
			}
			t := 1 - (dist-radius)/feather
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			c := rl.GetImageColor(*img, x, y)
			c.A = uint8(float32(c.A) * t)
			rl.ImageDrawPixel(img, x, y, c)
		}
	}
}

func roundnessNormForCornerPx(w, h, cornerPx int32) float32 {
	m := min(w, h)
	if m < 1 || cornerPx <= 0 {
		return 0
	}
	return min(float32(2*cornerPx)/float32(m), 1)
}

func drawRectRoundedXYWH(x, y, w, h int32, cornerPx int32, col rl.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	rec := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	rl.DrawRectangleRounded(rec, roundnessNormForCornerPx(w, h, cornerPx), uiCornerSegments, col)
}

// drawRectCircularRoundedXYWH — заокруглення чвертинами кола (як у imageApplyRoundedCorners).
func drawRectCircularRoundedXYWH(x, y, w, h, cornerPx int32, col rl.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if cornerPx <= 0 {
		rl.DrawRectangle(x, y, w, h, col)
		return
	}
	r := cornerPx
	maxR := min(w, h) / 2
	if r > maxR {
		r = maxR
	}
	if r <= 0 {
		rl.DrawRectangle(x, y, w, h, col)
		return
	}
	rf := float32(r)
	if w > 2*r {
		rl.DrawRectangle(x+r, y, w-2*r, h, col)
	}
	if h > 2*r {
		rl.DrawRectangle(x, y+r, w, h-2*r, col)
	}
	rl.DrawCircleV(rl.NewVector2(float32(x)+rf, float32(y)+rf), rf, col)
	rl.DrawCircleV(rl.NewVector2(float32(x+w)-rf, float32(y)+rf), rf, col)
	rl.DrawCircleV(rl.NewVector2(float32(x)+rf, float32(y+h)-rf), rf, col)
	rl.DrawCircleV(rl.NewVector2(float32(x+w)-rf, float32(y+h)-rf), rf, col)
}

// drawIconCircularBorderRing — рамка поверх контенту (не під ним): однакова товщина на прямих і дугах.
func drawIconCircularBorderRing(x, y, w, h, outerR, innerR int32, col rl.Color) {
	if col.A == 0 || w <= 0 || h <= 0 {
		return
	}
	ro := outerR
	ri := innerR
	if ro <= ri {
		return
	}
	maxOuter := min(w, h) / 2
	if ro > maxOuter {
		ro = maxOuter
	}
	if ri > ro {
		ri = ro - 1
	}
	if ri < 0 {
		ri = 0
	}
	bw := ro - ri
	if bw < 1 {
		return
	}
	rif := float32(ri)
	rof := float32(ro)
	segs := uiCornerSegments / 4
	if segs < 6 {
		segs = 6
	}
	if w > 2*ro {
		rl.DrawRectangle(x+ro, y, w-2*ro, bw, col)
		rl.DrawRectangle(x+ro, y+h-bw, w-2*ro, bw, col)
	}
	if h > 2*ro {
		rl.DrawRectangle(x, y+ro, bw, h-2*ro, col)
		rl.DrawRectangle(x+w-bw, y+ro, bw, h-2*ro, col)
	}
	rl.DrawRing(rl.NewVector2(float32(x)+rof, float32(y)+rof), rif, rof, 180, 270, segs, col)
	rl.DrawRing(rl.NewVector2(float32(x+w)-rof, float32(y)+rof), rif, rof, 270, 360, segs, col)
	rl.DrawRing(rl.NewVector2(float32(x+w)-rof, float32(y+h)-rof), rif, rof, 0, 90, segs, col)
	rl.DrawRing(rl.NewVector2(float32(x)+rof, float32(y+h)-rof), rif, rof, 90, 180, segs, col)
}

const (
	modalOverlayAlpha = 210
	modalPanelAlpha   = 250
	modalBorderInset  int32 = 2
)

// modalDialog — вміст центрованої модалки (заголовок + опційний підзаголовок / тіло).
type modalDialog struct {
	Title         string
	TitleFont     rl.Font
	TitleSize     float32
	TitleColor    rl.Color // A==0 → theme.Text
	Subtitle      string
	SubtitleFont  rl.Font
	SubtitleSize  float32
	SubtitleColor rl.Color // A==0 → theme.TextMuted
	BodyLines     []string // додаткові рядки під subtitle (напр. помилка runner)
	BodyFont      rl.Font
	BodySize      float32
	BodyColor     rl.Color // A==0 → theme.TextMuted
}

// modalDialogBox — розміри модалки; нулі → масштабовані значення за замовчуванням.
type modalDialogBox struct {
	MaxWidth int32 // 0 → 520
	Height   int32 // 0 → 120
	Padding  int32 // 0 → 20
	LineGap  int32 // 0 → 12 (між заголовком і підзаголовком)
}

func modalColorOr(c, fallback rl.Color) rl.Color {
	if c.A == 0 {
		return fallback
	}
	return c
}

// drawModalDialog — затемнений fullscreen + картка з рамкою chrome.
func drawModalDialog(sw, sh int32, lay menuLayout, theme menuTheme, dlg modalDialog, box modalDialogBox) {
	overlay := theme.BG
	overlay.A = modalOverlayAlpha
	rl.DrawRectangle(0, 0, sw, sh, overlay)

	maxW := box.MaxWidth
	if maxW == 0 {
		maxW = scaleU32(lay.S, 520)
	}
	boxW := min(sw-lay.M*2, maxW)
	pad := box.Padding
	if pad == 0 {
		pad = scaleU32(lay.S, 20)
	}
	lineGap := box.LineGap
	if lineGap == 0 {
		lineGap = scaleU32(lay.S, 12)
	}
	bodyFont := dlg.BodyFont
	if !rl.IsFontValid(bodyFont) {
		bodyFont = dlg.SubtitleFont
	}
	bodySize := dlg.BodySize
	if bodySize <= 0 {
		bodySize = dlg.SubtitleSize
	}
	innerW := boxW - 2*pad
	if innerW < 40 {
		innerW = 40
	}
	innerWf := float32(innerW)

	titleLines := wrapUITextToWidth(dlg.TitleFont, dlg.Title, dlg.TitleSize, innerWf, 0)
	var subLines []string
	if dlg.Subtitle != "" {
		subLines = wrapUITextToWidth(dlg.SubtitleFont, dlg.Subtitle, dlg.SubtitleSize, innerWf, 0)
	}
	var bodyLines []string
	if bodySize > 0 {
		for _, block := range dlg.BodyLines {
			bodyLines = append(bodyLines, wrapUITextToWidth(bodyFont, block, bodySize, innerWf, 0)...)
		}
	}

	textStep := func(fontSize float32) int32 {
		s := int32(fontSize) + lineGap/2
		if s < int32(fontSize)+2 {
			return int32(fontSize) + 2
		}
		return s
	}

	boxH := box.Height
	if boxH == 0 {
		boxH = scaleU32(lay.S, 48)
		if len(titleLines) > 0 {
			boxH += int32(len(titleLines))*textStep(dlg.TitleSize) + lay.TextGap
		} else if dlg.Title != "" {
			boxH += textStep(dlg.TitleSize) + lay.TextGap
		}
		if len(subLines) > 0 {
			boxH += int32(len(subLines)) * textStep(dlg.SubtitleSize)
			if len(bodyLines) > 0 {
				boxH += lineGap
			}
		}
		if len(bodyLines) > 0 {
			if len(subLines) == 0 && len(titleLines) > 0 {
				boxH += lineGap
			}
			boxH += int32(len(bodyLines)) * textStep(bodySize)
		}
		maxH := sh - lay.M*4
		if boxH > maxH {
			boxH = maxH
		}
	}
	boxX := (sw - boxW) / 2
	boxY := (sh - boxH) / 2

	panel := theme.BG
	panel.A = modalPanelAlpha
	outerCorner := lay.CornerPx * 2
	drawRectRoundedXYWH(boxX, boxY, boxW, boxH, outerCorner, colorAlpha(theme.ChromeBase, 1))
	inset := modalBorderInset
	drawRectRoundedXYWH(boxX+inset, boxY+inset, boxW-2*inset, boxH-2*inset, outerCorner, panel)

	tx := boxX + pad
	ty := boxY + pad

	titleCol := modalColorOr(dlg.TitleColor, theme.Text)
	titleStep := textStep(dlg.TitleSize)
	if len(titleLines) == 0 && dlg.Title != "" {
		titleLines = []string{dlg.Title}
	}
	for _, line := range titleLines {
		drawUIText(dlg.TitleFont, line, tx, ty, dlg.TitleSize, titleCol)
		ty += titleStep
	}
	if len(subLines) > 0 {
		ty += lay.TextGap
		subCol := modalColorOr(dlg.SubtitleColor, theme.TextMuted)
		subStep := textStep(dlg.SubtitleSize)
		for _, line := range subLines {
			drawUIText(dlg.SubtitleFont, line, tx, ty, dlg.SubtitleSize, subCol)
			ty += subStep
		}
	}
	if len(bodyLines) > 0 {
		if len(subLines) > 0 || len(titleLines) > 0 {
			ty += lineGap
		}
		bodyCol := modalColorOr(dlg.BodyColor, theme.TextMuted)
		bodyStep := textStep(bodySize)
		for _, line := range bodyLines {
			drawUIText(bodyFont, line, tx, ty, bodySize, bodyCol)
			ty += bodyStep
		}
	}
}

// drawRoundedIcon — іконка з рамкою; w×h (зазвичай квадрат або 16:9 тощо).
func drawRoundedIcon(x, y, w, h int32, opts RoundedIconOpts) {
	if w <= 0 || h <= 0 {
		return
	}
	ix, iy := x, y
	iw, ih := w, h
	bw := opts.BorderPx
	if bw <= 0 && opts.Border.A > 0 {
		bw = iconBorderBasePx
	}
	innerCorner := textureCornerRadiusPx(min(iw, ih))
	if opts.Border.A > 0 && bw > 0 {
		minSz := min(w, h)
		if bw*2 >= minSz {
			bw = minSz/2 - 1
			if bw < 1 {
				bw = 1
			}
		}
		ix += bw
		iy += bw
		iw -= 2 * bw
		ih -= 2 * bw
		if iw < 1 || ih < 1 {
			return
		}
		innerCorner = textureCornerRadiusPx(min(iw, ih))
		outerCorner := innerCorner + bw
		maxOuter := min(w, h) / 2
		if outerCorner > maxOuter {
			outerCorner = maxOuter
		}
	}
	if opts.HaveTex {
		tint := rl.White
		if opts.Dim {
			tint = opts.DimColor
		}
		drawScaledTexture(opts.Tex, ix, iy, iw, ih, tint)
	} else {
		drawRectCircularRoundedXYWH(ix, iy, iw, ih, innerCorner, opts.Placeholder)
	}
	if opts.Border.A > 0 && bw > 0 {
		outerCorner := innerCorner + bw
		maxOuter := min(w, h) / 2
		if outerCorner > maxOuter {
			outerCorner = maxOuter
		}
		drawIconCircularBorderRing(x, y, w, h, outerCorner, innerCorner, opts.Border)
	}
}

func imageExtsForURL(u string) []string {
	lower := strings.ToLower(u)
	switch {
	case strings.Contains(lower, ".png"):
		return []string{".png", ".jpg", ".jpeg"}
	case strings.Contains(lower, ".webp"):
		return []string{".webp", ".png", ".jpg"}
	case strings.Contains(lower, ".jpg"), strings.Contains(lower, ".jpeg"):
		return []string{".jpg", ".png"}
	default:
		return []string{".jpg", ".png", ".jpeg", ".webp"}
	}
}

func drawScaledTexture(tex rl.Texture2D, x, y, w, h int32, tint rl.Color) {
	if w <= 0 || h <= 0 || tex.Width <= 0 || tex.Height <= 0 {
		return
	}
	src := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
	dst := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, tint)
}

// drawTextureCover draws tex to fill sw×sh (center crop). zoom > 1 enlarges the image (macOS-style menu transition).
func drawTextureCover(tex rl.Texture2D, sw, sh int32, tint rl.Color, zoom ...float32) {
	tw := float32(tex.Width)
	th := float32(tex.Height)
	if tw < 1 || th < 1 || sw <= 0 || sh <= 0 {
		return
	}
	z := float32(1)
	if len(zoom) > 0 && zoom[0] > 0 {
		z = zoom[0]
	}
	scale := max(float32(sw)/tw, float32(sh)/th) * z
	dw := int32(tw*scale + 0.5)
	dh := int32(th*scale + 0.5)
	dx := (sw - dw) / 2
	dy := (sh - dh) / 2
	drawScaledTexture(tex, dx, dy, dw, dh, tint)
}

func drawScrollBar(trackX, trackY, trackH, barW int32, scroll, maxScroll int32, track, thumb rl.Color, cornerPx int32) {
	drawRectRoundedXYWH(trackX, trackY, barW, trackH, min(cornerPx, barW/2+1), track)
	if maxScroll <= 0 {
		return
	}
	const minThumb = int32(24)
	thumbH := int32(float32(trackH) * float32(trackH) / float32(trackH+maxScroll))
	if thumbH < minThumb {
		thumbH = minThumb
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	thumbY := trackY
	if maxScroll > 0 {
		thumbY += int32(float32(trackH-thumbH) * float32(scroll) / float32(maxScroll))
	}
	drawRectRoundedXYWH(trackX, thumbY, barW, thumbH, min(cornerPx, barW/2+1), thumb)
}

func scaledIconBorderPx(s float32) int32 {
	bw := scaleU32(s, iconBorderBasePx)
	if bw < 1 {
		return 1
	}
	return bw
}

func placeholderPosterColor(bg rl.Color) rl.Color {
	pulse := float32(0.5 + 0.5*math.Sin(rl.GetTime()*4))
	return colorBrighten(bg, uint8(20+pulse*14))
}
