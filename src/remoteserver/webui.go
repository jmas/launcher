package remoteserver

import (
	"encoding/json"
	"html/template"
	"strings"
)

// LangChoice is one locale offered in setup mode.
type LangChoice struct {
	Code  string
	Label string
}

// WebUI — localized copy for remote HTTP pages (from langs/*.json).
type WebUI struct {
	Lang string

	TitlePlay  string
	TitlePIN   string
	TitleSetup string

	PlayHeading string
	PlayHint    string
	URLLabel    string

	MenuHeading   string
	MenuHint      string
	MenuBack      string
	MenuHome      string
	MenuBusy      string
	MenuLoading   string
	OpenMenuHeading string
	OpenMenuHint    string
	OpenMenuLabel   string

	PlaybackHeading string
	PlaybackHint    string
	PlaybackClose   string

	LegendSummary string
	LegendLoading string

	PinHint   string
	PinSubmit string

	SetupAPSSID string

	LangPickTitle string
	LangPickHint  string
	LangChoices   []LangChoice

	SetupHeading      string
	SetupHint         string
	SetupStep1        string
	SetupStep2        string
	SetupStep3        string
	WifiSSIDLabel     string
	WifiPasswordLabel string
	WifiSubmit        string
	WifiEmptySSID     string
	WifiSaving        string
	WifiSaved         string
	WifiError         string

	ExtractorNoYtdlp    string
	ExtractorListFailed string

	LegendCountFmt  string
	LegendFailed    string
	StatusSending   string
	StatusQueued    string
	StatusStopping  string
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
		"menuHint":       w.MenuHint,
		"menuBusy":       w.MenuBusy,
		"menuLoading":    w.MenuLoading,
		"playbackClose":  w.PlaybackClose,
		"statusStopping": w.StatusStopping,
		"pinEmpty":       w.PinEmpty,
		"pinChecking":    w.PinChecking,
		"pinWrong":       w.PinWrong,
		"pinOk":          w.PinOk,
		"pinOfflineFmt":  w.PinOfflineFmt,
		"wifiEmptySSID":  w.WifiEmptySSID,
		"wifiSaving":     w.WifiSaving,
		"wifiSaved":      w.WifiSaved,
		"wifiError":      w.WifiError,
	}
	b, _ := json.Marshal(m)
	return template.JS(b)
}
