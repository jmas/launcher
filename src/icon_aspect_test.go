package main

import "testing"

func TestParseIconAspect(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in       string
		w, h     float32
		original bool
	}{
		{"", 1, 1, false},
		{"square", 1, 1, false},
		{"16:9", 16, 9, false},
		{"4/3", 4, 3, false},
		{"original", 0, 0, true},
		{"2:1", 2, 1, false},
	}
	for _, tc := range cases {
		a := ParseIconAspect(tc.in)
		if tc.original {
			if !a.IsOriginal() {
				t.Errorf("%q: want original", tc.in)
			}
			continue
		}
		if a.W != tc.w || a.H != tc.h {
			t.Errorf("%q: got %g:%g want %g:%g", tc.in, a.W, a.H, tc.w, tc.h)
		}
	}
}

func TestMenuItemIconAspectOverride(t *testing.T) {
	t.Parallel()
	menu := &menuConfig{IconAspect: "16:9"}
	item := menuItem{IconAspect: "4:3"}
	a := menuItemIconAspect(menu, item)
	if a.W != 4 || a.H != 3 {
		t.Fatalf("item override: got %g:%g", a.W, a.H)
	}
}

func TestIconThumbDimensions16x9(t *testing.T) {
	t.Parallel()
	lay := menuLayout{ThumbSize: 72, RowH: 88, ThumbPad: 8}
	w, h := iconThumbDimensions(lay, IconAspect{16, 9})
	if h != 72 {
		t.Fatalf("h = %d want 72", h)
	}
	wantW := int32(128)
	if w != wantW {
		t.Fatalf("w = %d want %d", w, wantW)
	}
}
