package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// headerClockFormat returns date and time strings for the menu header clock.
func headerClockFormat(lang string, ui uiStrings, now time.Time) (dateLine, timeLine string) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "ua" {
		lang = "uk"
	}
	switch lang {
	case "uk":
		m := int(now.Month())
		if m < 1 || m > 12 {
			m = 1
		}
		month := uiMonthGenitive(ui, m)
		if strings.TrimSpace(month) == "" {
			// Fallback when translation keys are missing.
			month = now.Format("Jan")
		}
		dateLine = fmt.Sprintf("%d %s %d", now.Day(), month, now.Year())
		timeLine = now.Format("15:04")
	default:
		if localeUses12Hour() {
			dateLine = now.Format("Jan 2, 2006")
			timeLine = now.Format("3:04 PM")
		} else {
			dateLine = now.Format("2 Jan 2006")
			timeLine = now.Format("15:04")
		}
	}
	return dateLine, timeLine
}

func uiMonthGenitive(ui uiStrings, month int) string {
	switch month {
	case 1:
		return ui.MonthGen01
	case 2:
		return ui.MonthGen02
	case 3:
		return ui.MonthGen03
	case 4:
		return ui.MonthGen04
	case 5:
		return ui.MonthGen05
	case 6:
		return ui.MonthGen06
	case 7:
		return ui.MonthGen07
	case 8:
		return ui.MonthGen08
	case 9:
		return ui.MonthGen09
	case 10:
		return ui.MonthGen10
	case 11:
		return ui.MonthGen11
	case 12:
		return ui.MonthGen12
	default:
		return ""
	}
}

func localeUses12Hour() bool {
	for _, key := range []string{"LC_TIME", "LC_ALL", "LANG", "LANGUAGE"} {
		v := strings.ToUpper(os.Getenv(key))
		switch {
		case strings.Contains(v, "_US"),
			strings.HasSuffix(v, ".US"),
			strings.Contains(v, "EN-US"):
			return true
		case strings.Contains(v, "_GB"),
			strings.Contains(v, "_UK"),
			strings.Contains(v, "_AU"),
			strings.Contains(v, "_NZ"),
			strings.Contains(v, "_IE"),
			strings.Contains(v, "_DE"),
			strings.Contains(v, "_FR"),
			strings.Contains(v, "_UA"):
			return false
		}
	}
	return true
}
