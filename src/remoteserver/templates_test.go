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
		LegendSummary: "S", LegendLoading: "L",
		LegendCountFmt: "%d", LegendFailed: "f",
		StatusSending: "s", StatusQueued: "q", StatusError: "e",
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
