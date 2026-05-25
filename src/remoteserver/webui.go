package remoteserver

import (
	"encoding/json"
	"html/template"
	"strings"
)

// WebUI — localized copy for remote HTTP pages (from langs/*.json).
type WebUI struct {
	Lang string

	TitlePlay string
	TitlePIN  string

	PlayHeading string
	PlayHint    string
	URLLabel    string

	LegendSummary string
	LegendLoading string

	PinHint   string
	PinSubmit string

	ExtractorNoYtdlp    string
	ExtractorListFailed string

	LegendCountFmt  string
	LegendFailed    string
	StatusSending   string
	StatusQueued    string
	StatusError     string
	PinEmpty        string
	PinChecking     string
	PinWrong        string
	PinOk           string
	PinOfflineFmt   string
}

func (w WebUI) HTMLLang() string {
	if strings.TrimSpace(w.Lang) == "uk" {
		return "uk"
	}
	return "en"
}

// ScriptI18n is embedded in pages for client-side status messages.
func (w WebUI) ScriptI18n() template.JS {
	m := map[string]string{
		"legendCountFmt": w.LegendCountFmt,
		"legendFailed":   w.LegendFailed,
		"statusSending":  w.StatusSending,
		"statusQueued":   w.StatusQueued,
		"statusError":    w.StatusError,
		"pinEmpty":       w.PinEmpty,
		"pinChecking":    w.PinChecking,
		"pinWrong":       w.PinWrong,
		"pinOk":          w.PinOk,
		"pinOfflineFmt":  w.PinOfflineFmt,
	}
	b, _ := json.Marshal(m)
	return template.JS(b)
}
