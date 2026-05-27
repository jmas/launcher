package main

import (
	"testing"
	"time"
)

func TestHeaderClockFormatEnglish12h(t *testing.T) {
	t.Setenv("LANG", "en_US.UTF-8")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_TIME", "")
	now := time.Date(2026, 5, 27, 14, 30, 0, 0, time.UTC)
	date, clock := headerClockFormat("en", uiStrings{}, now)
	if date != "May 27, 2026" {
		t.Fatalf("date = %q, want May 27, 2026", date)
	}
	if clock != "2:30 PM" {
		t.Fatalf("time = %q, want 2:30 PM", clock)
	}
}

func TestHeaderClockFormatEnglish24h(t *testing.T) {
	t.Setenv("LANG", "en_GB.UTF-8")
	t.Setenv("LC_ALL", "")
	now := time.Date(2026, 5, 27, 14, 30, 0, 0, time.UTC)
	date, clock := headerClockFormat("en", uiStrings{}, now)
	if date != "27 May 2026" {
		t.Fatalf("date = %q, want 27 May 2026", date)
	}
	if clock != "14:30" {
		t.Fatalf("time = %q, want 14:30", clock)
	}
}

func TestHeaderClockFormatUkrainian(t *testing.T) {
	now := time.Date(2026, 5, 27, 9, 5, 0, 0, time.UTC)
	ui := uiStrings{
		MonthGen05: "травня",
	}
	date, clock := headerClockFormat("uk", ui, now)
	if date != "27 травня 2026" {
		t.Fatalf("date = %q, want 27 травня 2026", date)
	}
	if clock != "09:05" {
		t.Fatalf("time = %q, want 09:05", clock)
	}
}
