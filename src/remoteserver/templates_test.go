package remoteserver

import (
	"bytes"
	"strings"
	"testing"
)

func TestPageTemplatesExecute(t *testing.T) {
	ui := WebUI{
		Lang: "en", TitlePlay: "Play", TitlePIN: "Code", TitleSetup: "WiFi",
		PlayHeading: "H", PlayHint: "hint", URLLabel: "Link",
		MenuHeading: "Menu", MenuHint: "mh", MenuBack: "Back", MenuHome: "Home",
		MenuBusy: "busy", MenuLoading: "load",
		OpenMenuHeading: "Open", OpenMenuHint: "oh", OpenMenuLabel: "Menu URL",
		PlaybackHeading: "Now", PlaybackHint: "ph", PlaybackClose: "Stop",
		LegendSummary: "S", LegendLoading: "L",
		LegendCountFmt: "%d", LegendFailed: "f",
		StatusSending: "s", StatusQueued: "q", StatusStopping: "x", StatusError: "e",
		PinEmpty: "p", PinChecking: "c", PinWrong: "w", PinOk: "o",
		PinOfflineFmt: "%s", PinHint: "h", PinSubmit: "Go",
		LangPickTitle: "Lang", LangPickHint: "hint",
		LangChoices: []LangChoice{{Code: "en", Label: "English"}, {Code: "uk", Label: "UA"}},
		SetupHeading: "Setup", SetupHint: "hint",
		SetupStep1: "① Wi‑Fi → TestAP", SetupStep2: "② QR", SetupStep3: "③ Home",
		WifiSSIDLabel: "SSID", WifiPasswordLabel: "Pass",
		WifiSubmit: "Save", WifiEmptySSID: "empty", WifiSaving: "saving", WifiSaved: "ok", WifiError: "err",
	}
	for _, name := range []string{"index.html", "pin.html", "setup.html", "setup-lang.html"} {
		var buf bytes.Buffer
		if err := pageTemplates.ExecuteTemplate(&buf, name, ui); err != nil {
			t.Fatalf("ExecuteTemplate(%q): %v", name, err)
		}
		if !strings.Contains(buf.String(), "<html") {
			t.Fatalf("ExecuteTemplate(%q): empty or invalid HTML", name)
		}
	}
}
