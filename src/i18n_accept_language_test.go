package main

import "testing"

func TestAcceptLanguageHeader(t *testing.T) {
	t.Parallel()
	tests := []struct {
		lang string
		want string
	}{
		{"uk", "uk,en;q=0.9"},
		{"ua", "uk,en;q=0.9"},
		{"en", "en"},
		{"fr", "en"},
		{"", "en"},
	}
	for _, tc := range tests {
		if got := acceptLanguageHeader(tc.lang); got != tc.want {
			t.Errorf("acceptLanguageHeader(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
}
