package main

import "testing"

func TestDownloadPercent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		read, total int64
		want        int
	}{
		{0, 0, -1},
		{50, 200, 25},
		{200, 200, 100},
		{0, 1000, 0},
	}
	for _, tc := range cases {
		if got := downloadPercent(tc.read, tc.total); got != tc.want {
			t.Fatalf("downloadPercent(%d,%d)=%d want %d", tc.read, tc.total, got, tc.want)
		}
	}
}

func TestFormatDownloadProgressMessage(t *testing.T) {
	t.Parallel()
	ui, err := loadLangFile("en")
	if err != nil {
		t.Fatal(err)
	}
	if formatDownloadProgressMessage(ui, -1) != "Downloading…" {
		t.Fatal("indeterminate message")
	}
	if formatDownloadProgressMessage(ui, 42) != "Downloading… 42%" {
		t.Fatal("percent message")
	}
}
