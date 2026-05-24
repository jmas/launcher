package main

import (
	"fmt"
	"strconv"
	"strings"
)

// IconAspect is width:height for menu item thumbnails (default 1:1 square).
type IconAspect struct {
	W, H float32
}

func IconAspectSquare() IconAspect { return IconAspect{1, 1} }

func (a IconAspect) IsOriginal() bool { return a.W <= 0 || a.H <= 0 }

func (a IconAspect) Ratio() float32 {
	if a.IsOriginal() {
		return 0
	}
	if a.H <= 0 {
		return 1
	}
	return a.W / a.H
}

func (a IconAspect) CacheKey() string {
	if a.IsOriginal() {
		return "original"
	}
	return fmt.Sprintf("%g:%g", a.W, a.H)
}

// ParseIconAspect parses menu JSON iconAspect (menu or item).
// Values: square (default), original, 16:9, 4:3, 3:2, or W:H / W/H.
func ParseIconAspect(s string) IconAspect {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "", "square", "1:1", "1/1":
		return IconAspectSquare()
	case "original", "auto", "source":
		return IconAspect{0, 0}
	case "16:9", "16/9":
		return IconAspect{16, 9}
	case "4:3", "4/3":
		return IconAspect{4, 3}
	case "3:2", "3/2":
		return IconAspect{3, 2}
	case "2:3", "2/3":
		return IconAspect{2, 3}
	}
	sep := ":"
	if strings.Contains(s, "/") {
		sep = "/"
	}
	if strings.Contains(s, sep) {
		parts := strings.SplitN(s, sep, 2)
		if len(parts) == 2 {
			w, okW := parseAspectNum(parts[0])
			h, okH := parseAspectNum(parts[1])
			if okW && okH {
				return IconAspect{w, h}
			}
		}
	}
	return IconAspectSquare()
}

func parseAspectNum(s string) (float32, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 32)
	if err != nil || f <= 0 {
		return 0, false
	}
	return float32(f), true
}

func menuItemIconAspect(menu *menuConfig, item menuItem) IconAspect {
	if a := strings.TrimSpace(item.IconAspect); a != "" {
		return ParseIconAspect(a)
	}
	if menu != nil {
		if a := strings.TrimSpace(menu.IconAspect); a != "" {
			return ParseIconAspect(a)
		}
	}
	return IconAspectSquare()
}

// iconThumbDimensions — on-screen icon size (height = row thumb; width from aspect).
func iconThumbDimensions(lay menuLayout, aspect IconAspect) (w, h int32) {
	h = lay.ThumbSize
	if aspect.IsOriginal() || aspect.Ratio() <= 0 {
		return h, h
	}
	w = int32(float32(h)*aspect.Ratio() + 0.5)
	maxW := lay.ThumbSize * 3
	if w > maxW {
		w = maxW
	}
	if w < 1 {
		w = 1
	}
	return w, h
}

func iconBakeBasePx(lay menuLayout, aspect IconAspect) int32 {
	_, h := iconThumbDimensions(lay, aspect)
	px := h * 2
	if px < 32 {
		px = 32
	}
	if px > textureMaxDimForRounding {
		px = textureMaxDimForRounding
	}
	return px
}

func iconLoadKey(src string, aspect IconAspect) string {
	return strings.TrimSpace(src) + "\x1e" + aspect.CacheKey()
}
