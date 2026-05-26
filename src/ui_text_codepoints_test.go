package main

import "testing"

func TestFontCodepointsIncludesSetupSymbols(t *testing.T) {
	cps := fontCodepoints()
	has := func(r rune) bool {
		for _, c := range cps {
			if c == r {
				return true
			}
		}
		return false
	}
	for _, r := range []rune("①②③↑↓→·\u2011") {
		if !has(r) {
			t.Errorf("font atlas missing U+%04X", r)
		}
	}
}
