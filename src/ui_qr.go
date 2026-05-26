//go:build unix || windows

package main

import (
	"strings"

	"github.com/skip2/go-qrcode"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// qrPanel caches the QR texture for the remote play URL.
type qrPanel struct {
	url string
	tex rl.Texture2D
	ok  bool
}

func (q *qrPanel) unload() {
	if q.ok {
		rl.UnloadTexture(q.tex)
		q.ok = false
	}
}

func (q *qrPanel) ensure(url string, encodePx int) {
	url = strings.TrimSpace(url)
	if url == "" {
		q.unload()
		q.url = ""
		return
	}
	if q.ok && q.url == url {
		return
	}
	q.unload()
	q.url = url
	if encodePx < 48 {
		encodePx = 48
	}
	if encodePx > 256 {
		encodePx = 256
	}
	png, err := qrcode.Encode(url, qrcode.Low, encodePx)
	if err != nil {
		return
	}
	img := rl.LoadImageFromMemory(".png", png, int32(len(png)))
	if img.Width <= 0 {
		rl.UnloadImage(img)
		return
	}
	q.tex = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	q.ok = true
}

// remoteQRPanelSize — місце в заголовку лише під QR (без підписів).
func remoteQRPanelSize(lay menuLayout) (w, h int32) {
	qrSize := lay.ThumbSize
	pad := scaleU32(lay.S, 6)
	w = pad*2 + qrSize
	h = pad*2 + qrSize
	if h > lay.HeaderBlockH-scaleU32(lay.S, 4) {
		h = lay.HeaderBlockH - scaleU32(lay.S, 4)
	}
	return w, h
}

// drawRemoteQRPanel — QR у заголовку; alignRight = правий край (як у скролбара).
func drawRemoteQRPanel(headerRowY, alignRight int32, lay menuLayout, q *qrPanel, pageURL string) {
	if pageURL == "" {
		return
	}
	qrSize := lay.ThumbSize
	q.ensure(pageURL, int(qrSize*2))
	if !q.ok {
		return
	}

	innerX := alignRight - qrSize
	innerY := headerRowY + (lay.RowH-qrSize)/2
	whiteCorner := min(lay.CornerPx, max(2, qrSize/5))
	drawRectRoundedXYWH(innerX, innerY, qrSize, qrSize, max(2, whiteCorner), rl.White)

	padIn := scaleU32(lay.S, 3)
	dst := qrSize - 2*padIn
	src := rl.NewRectangle(0, 0, float32(q.tex.Width), float32(q.tex.Height))
	dstR := rl.NewRectangle(
		float32(innerX+padIn),
		float32(innerY+padIn),
		float32(dst),
		float32(dst),
	)
	rl.DrawTexturePro(q.tex, src, dstR, rl.Vector2{}, 0, rl.White)
}

// drawQRPanelCentered — QR for setup / full-screen flows (horizontal center at cx).
func drawQRPanelCentered(cx, topY int32, lay menuLayout, q *qrPanel, pageURL string) {
	if pageURL == "" {
		return
	}
	qrSize := lay.ThumbSize
	q.ensure(pageURL, int(qrSize*2))
	if !q.ok {
		return
	}
	innerX := cx - qrSize/2
	innerY := topY
	whiteCorner := min(lay.CornerPx, max(2, qrSize/5))
	drawRectRoundedXYWH(innerX, innerY, qrSize, qrSize, max(2, whiteCorner), rl.White)

	padIn := scaleU32(lay.S, 3)
	dst := qrSize - 2*padIn
	src := rl.NewRectangle(0, 0, float32(q.tex.Width), float32(q.tex.Height))
	dstR := rl.NewRectangle(
		float32(innerX+padIn),
		float32(innerY+padIn),
		float32(dst),
		float32(dst),
	)
	rl.DrawTexturePro(q.tex, src, dstR, rl.Vector2{}, 0, rl.White)
}
