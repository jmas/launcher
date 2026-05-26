package remoteserver

import (
	"bytes"
	"strings"
	"testing"
)

func TestPageTemplatesExecute(t *testing.T) {
	ui := WebUI{
		Lang: "en", TitlePlay: "Play", TitlePIN: "Code",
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
	}
	for _, name := range []string{"index.html", "pin.html"} {
		var buf bytes.Buffer
		if err := pageTemplates.ExecuteTemplate(&buf, name, ui); err != nil {
			t.Fatalf("ExecuteTemplate(%q): %v", name, err)
		}
		if !strings.Contains(buf.String(), "<html") {
			t.Fatalf("ExecuteTemplate(%q): empty or invalid HTML", name)
		}
	}
}
