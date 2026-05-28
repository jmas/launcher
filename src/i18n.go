package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// uiStrings — UI copy from langs/*.json (flat JSON for Crowdin, Lokalise, etc.).
type uiStrings struct {
	LocaleLabel            string `json:"locale_label"`
	WindowTitle            string `json:"window_title"`
	MenuHelpline           string `json:"menu_helpline"`
	MenuRefreshFailedFmt   string `json:"menu_refresh_failed_fmt"`
	DigitPickFmt           string `json:"digit_pick_fmt"`
	ItemCountFmt           string `json:"item_count_fmt"`
	AlertTitle             string `json:"alert_title"`
	AlertDismiss           string `json:"alert_dismiss"`
	MonthGen01             string `json:"month_gen_01"`
	MonthGen02             string `json:"month_gen_02"`
	MonthGen03             string `json:"month_gen_03"`
	MonthGen04             string `json:"month_gen_04"`
	MonthGen05             string `json:"month_gen_05"`
	MonthGen06             string `json:"month_gen_06"`
	MonthGen07             string `json:"month_gen_07"`
	MonthGen08             string `json:"month_gen_08"`
	MonthGen09             string `json:"month_gen_09"`
	MonthGen10             string `json:"month_gen_10"`
	MonthGen11             string `json:"month_gen_11"`
	MonthGen12             string `json:"month_gen_12"`
	RunnerStarting         string `json:"runner_starting"`
	RunnerMissing          string `json:"runner_missing"`
	RunnerFailedTitle      string `json:"runner_failed_title"`
	RunnerFailedGeneric    string `json:"runner_failed_generic"`
	RunnerExitUnexpected   string `json:"runner_exit_unexpected"`
	RunnerLauncherTimeout  string `json:"runner_launcher_timeout"`
	RunnerStartFailed      string `json:"runner_start_failed"`
	RunnerBadUsage         string `json:"runner_bad_usage"`
	LinkOpenFailed         string `json:"link_open_failed"`
	LinkInvalidType        string `json:"link_invalid_type"`
	LinkEmptyMenu          string `json:"link_empty_menu"`
	LinkNetwork            string `json:"link_network"`
	DigitItemNotFoundFmt   string `json:"digit_item_not_found_fmt"`
	EmptyURL               string `json:"empty_url"`
	PrepCancelHint         string `json:"prep_cancel_hint"`
	MenuLoading            string `json:"menu_loading"`
	MenuLoadTimeout        string `json:"menu_load_timeout"`
	DownloadProgress       string `json:"download_progress"`
	DownloadProgressPct    string `json:"download_progress_pct"`
	CacheReady             string `json:"cache_ready"`
	QuitConfirmMsg         string `json:"quit_confirm_msg"`
	QuitConfirmHint        string `json:"quit_confirm_hint"`
	RemotePlayTitle        string `json:"remote_play_title"`

	SetupWindowTitle string `json:"setup_window_title"`
	SetupLangTitle string `json:"setup_lang_title"`
	SetupLangKeys  string `json:"setup_lang_keys"`
	SetupStep1Fmt    string `json:"setup_step1_fmt"`
	SetupStep2       string `json:"setup_step2"`
	SetupStep3       string `json:"setup_step3"`

	RemoteWebTitlePlay         string `json:"remote_web_title_play"`
	RemoteWebTitlePIN          string `json:"remote_web_title_pin"`
	RemoteWebTitleSetup        string `json:"remote_web_title_setup"`
	RemoteWebPlayHeading       string `json:"remote_web_play_heading"`
	RemoteWebPlayHint          string `json:"remote_web_play_hint"`
	RemoteWebURLLabel          string `json:"remote_web_url_label"`
	RemoteWebMenuHeading       string `json:"remote_web_menu_heading"`
	RemoteWebMenuHint          string `json:"remote_web_menu_hint"`
	RemoteWebMenuBack          string `json:"remote_web_menu_back"`
	RemoteWebMenuHome          string `json:"remote_web_menu_home"`
	RemoteWebMenuBusy          string `json:"remote_web_menu_busy"`
	RemoteWebMenuLoading       string `json:"remote_web_menu_loading"`
	RemoteWebOpenMenuHeading   string `json:"remote_web_open_menu_heading"`
	RemoteWebOpenMenuHint      string `json:"remote_web_open_menu_hint"`
	RemoteWebOpenMenuLabel     string `json:"remote_web_open_menu_label"`
	RemoteWebPlaybackHeading   string `json:"remote_web_playback_heading"`
	RemoteWebPlaybackHint      string `json:"remote_web_playback_hint"`
	RemoteWebPlaybackClose     string `json:"remote_web_playback_close"`
	RemoteWebLegendSummary     string `json:"remote_web_legend_summary"`
	RemoteWebLegendLoading     string `json:"remote_web_legend_loading"`
	RemoteWebLegendCountFmt    string `json:"remote_web_legend_count_fmt"`
	RemoteWebLegendFailed      string `json:"remote_web_legend_failed"`
	RemoteWebStatusSending     string `json:"remote_web_status_sending"`
	RemoteWebStatusQueued      string `json:"remote_web_status_queued"`
	RemoteWebStatusStopping    string `json:"remote_web_status_stopping"`
	RemoteWebStatusError       string `json:"remote_web_status_error"`
	RemoteWebPinHint           string `json:"remote_web_pin_hint"`
	RemoteWebPinSubmit         string `json:"remote_web_pin_submit"`
	RemoteWebLangPickTitle     string `json:"remote_web_lang_pick_title"`
	RemoteWebLangPickHint      string `json:"remote_web_lang_pick_hint"`
	RemoteWebSetupHeading      string `json:"remote_web_setup_heading"`
	RemoteWebSetupHint         string `json:"remote_web_setup_hint"`
	RemoteWebWifiSSIDLabel     string `json:"remote_web_wifi_ssid_label"`
	RemoteWebWifiPasswordLabel string `json:"remote_web_wifi_password_label"`
	RemoteWebWifiSubmit        string `json:"remote_web_wifi_submit"`
	RemoteWebWifiEmptySSID     string `json:"remote_web_wifi_empty_ssid"`
	RemoteWebWifiSaving        string `json:"remote_web_wifi_saving"`
	RemoteWebWifiSaved         string `json:"remote_web_wifi_saved"`
	RemoteWebWifiError         string `json:"remote_web_wifi_error"`
	RemoteWebPinEmpty          string `json:"remote_web_pin_empty"`
	RemoteWebPinChecking       string `json:"remote_web_pin_checking"`
	RemoteWebPinWrong          string `json:"remote_web_pin_wrong"`
	RemoteWebPinOk             string `json:"remote_web_pin_ok"`
	RemoteWebPinOfflineFmt     string `json:"remote_web_pin_offline_fmt"`
	RemoteWebExtractorNoYtdlp  string `json:"remote_web_extractor_no_ytdlp"`
	RemoteWebExtractorListFail string `json:"remote_web_extractor_list_failed"`
}

func localeTag(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "C" || s == "POSIX" {
		return ""
	}
	if i := strings.IndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '@'); i >= 0 {
		s = s[:i]
	}
	s = strings.ToLower(s)
	s = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(s, ".utf-8"), ".utf8"), ".utf8")
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(s, "-", "_")
	if i := strings.IndexByte(s, '_'); i >= 0 {
		s = s[:i]
	}
	return s
}

func uiForLocale(lang string) (uiStrings, error) {
	en, err := loadLangFile("en")
	if err != nil {
		return uiStrings{}, err
	}
	if lang == "" || lang == "en" {
		return en, nil
	}
	loc, err := loadLangFile(lang)
	if err != nil {
		return en, nil
	}
	merged := mergeUIStrings(en, loc)
	finalizeUIStrings(&merged)
	return merged, nil
}

func langsDir() string {
	if d := strings.TrimSpace(os.Getenv("LAUNCHER_LANGS_DIR")); d != "" {
		return d
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Join(filepath.Dir(exe), "langs")
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			return d
		}
	}
	if root := findProjectRoot(); root != "" {
		return filepath.Join(root, "langs")
	}
	return "langs"
}

func loadLangFile(lang string) (uiStrings, error) {
	path := filepath.Join(langsDir(), lang+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		return uiStrings{}, fmt.Errorf("read %s: %w", path, err)
	}
	var s uiStrings
	if err := json.Unmarshal(b, &s); err != nil {
		return uiStrings{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if strings.TrimSpace(s.AlertTitle) == "" {
		s.AlertTitle = "Error"
	}
	if strings.TrimSpace(s.AlertDismiss) == "" {
		s.AlertDismiss = "Press Enter or Esc to close"
	}
	if strings.TrimSpace(s.RunnerMissing) == "" {
		s.RunnerMissing = `No runner for %q (expected runners/%s.sh)`
	}
	finalizeUIStrings(&s)
	return s, nil
}

func finalizeUIStrings(s *uiStrings) {
	if strings.TrimSpace(s.ItemCountFmt) == "" {
		s.ItemCountFmt = "%d / %d"
	}
	if strings.TrimSpace(s.RunnerStarting) == "" {
		s.RunnerStarting = "Opening…"
	}
	if strings.TrimSpace(s.RunnerFailedTitle) == "" {
		s.RunnerFailedTitle = "Something went wrong"
	}
	if strings.TrimSpace(s.RunnerFailedGeneric) == "" {
		s.RunnerFailedGeneric = "Something went wrong. Try again or pick another item."
	}
	if strings.TrimSpace(s.RunnerExitUnexpected) == "" {
		s.RunnerExitUnexpected = "The runner stopped before it finished."
	}
	if strings.TrimSpace(s.RunnerLauncherTimeout) == "" {
		s.RunnerLauncherTimeout = "This took too long and was stopped."
	}
	if strings.TrimSpace(s.RunnerStartFailed) == "" {
		s.RunnerStartFailed = "Could not start the runner."
	}
	if strings.TrimSpace(s.RunnerBadUsage) == "" {
		s.RunnerBadUsage = "The runner could not start (invalid options)."
	}
	if strings.TrimSpace(s.LinkOpenFailed) == "" {
		s.LinkOpenFailed = "Could not open this item."
	}
	if strings.TrimSpace(s.LinkInvalidType) == "" {
		s.LinkInvalidType = "This descriptor has an invalid or missing type."
	}
	if strings.TrimSpace(s.LinkEmptyMenu) == "" {
		s.LinkEmptyMenu = "The menu file has no items."
	}
	if strings.TrimSpace(s.LinkNetwork) == "" {
		s.LinkNetwork = "Could not download the menu. Check your connection."
	}
	if strings.TrimSpace(s.DigitItemNotFoundFmt) == "" {
		s.DigitItemNotFoundFmt = "Item %d is not in the list (1…%d)."
	}
	if strings.TrimSpace(s.EmptyURL) == "" {
		s.EmptyURL = "This item has no link."
	}
	if strings.TrimSpace(s.PrepCancelHint) == "" {
		s.PrepCancelHint = "Esc — cancel"
	}
	if strings.TrimSpace(s.MenuLoading) == "" {
		s.MenuLoading = "Loading…"
	}
	if strings.TrimSpace(s.MenuLoadTimeout) == "" {
		s.MenuLoadTimeout = "Loading took too long and was stopped."
	}
	if strings.TrimSpace(s.DownloadProgress) == "" {
		s.DownloadProgress = "Downloading…"
	}
	if strings.TrimSpace(s.DownloadProgressPct) == "" {
		s.DownloadProgressPct = "Downloading… %d%%"
	}
	if strings.TrimSpace(s.CacheReady) == "" {
		s.CacheReady = "Ready (cached)"
	}
	if strings.TrimSpace(s.MenuRefreshFailedFmt) == "" {
		s.MenuRefreshFailedFmt = "Could not refresh menu: %s"
	}
	if strings.TrimSpace(s.RemotePlayTitle) == "" {
		s.RemotePlayTitle = "Cast from remote device"
	}
}

func mergeUIStrings(base, over uiStrings) uiStrings {
	return uiStrings{
		WindowTitle:            pickString(over.WindowTitle, base.WindowTitle),
		MenuHelpline:           pickString(over.MenuHelpline, base.MenuHelpline),
		MenuRefreshFailedFmt:   pickString(over.MenuRefreshFailedFmt, base.MenuRefreshFailedFmt),
		DigitPickFmt:           pickString(over.DigitPickFmt, base.DigitPickFmt),
		ItemCountFmt:           pickString(over.ItemCountFmt, base.ItemCountFmt),
		AlertTitle:             pickString(over.AlertTitle, base.AlertTitle),
		AlertDismiss:           pickString(over.AlertDismiss, base.AlertDismiss),
		MonthGen01:             pickString(over.MonthGen01, base.MonthGen01),
		MonthGen02:             pickString(over.MonthGen02, base.MonthGen02),
		MonthGen03:             pickString(over.MonthGen03, base.MonthGen03),
		MonthGen04:             pickString(over.MonthGen04, base.MonthGen04),
		MonthGen05:             pickString(over.MonthGen05, base.MonthGen05),
		MonthGen06:             pickString(over.MonthGen06, base.MonthGen06),
		MonthGen07:             pickString(over.MonthGen07, base.MonthGen07),
		MonthGen08:             pickString(over.MonthGen08, base.MonthGen08),
		MonthGen09:             pickString(over.MonthGen09, base.MonthGen09),
		MonthGen10:             pickString(over.MonthGen10, base.MonthGen10),
		MonthGen11:             pickString(over.MonthGen11, base.MonthGen11),
		MonthGen12:             pickString(over.MonthGen12, base.MonthGen12),
		RunnerStarting:         pickString(over.RunnerStarting, base.RunnerStarting),
		RunnerMissing:          pickString(over.RunnerMissing, base.RunnerMissing),
		RunnerFailedTitle:      pickString(over.RunnerFailedTitle, base.RunnerFailedTitle),
		RunnerFailedGeneric:    pickString(over.RunnerFailedGeneric, base.RunnerFailedGeneric),
		RunnerExitUnexpected:   pickString(over.RunnerExitUnexpected, base.RunnerExitUnexpected),
		RunnerLauncherTimeout:  pickString(over.RunnerLauncherTimeout, base.RunnerLauncherTimeout),
		RunnerStartFailed:      pickString(over.RunnerStartFailed, base.RunnerStartFailed),
		RunnerBadUsage:         pickString(over.RunnerBadUsage, base.RunnerBadUsage),
		LinkOpenFailed:         pickString(over.LinkOpenFailed, base.LinkOpenFailed),
		LinkInvalidType:        pickString(over.LinkInvalidType, base.LinkInvalidType),
		LinkEmptyMenu:          pickString(over.LinkEmptyMenu, base.LinkEmptyMenu),
		LinkNetwork:            pickString(over.LinkNetwork, base.LinkNetwork),
		DigitItemNotFoundFmt:   pickString(over.DigitItemNotFoundFmt, base.DigitItemNotFoundFmt),
		EmptyURL:               pickString(over.EmptyURL, base.EmptyURL),
		PrepCancelHint:         pickString(over.PrepCancelHint, base.PrepCancelHint),
		MenuLoading:            pickString(over.MenuLoading, base.MenuLoading),
		MenuLoadTimeout:        pickString(over.MenuLoadTimeout, base.MenuLoadTimeout),
		DownloadProgress:       pickString(over.DownloadProgress, base.DownloadProgress),
		DownloadProgressPct:    pickString(over.DownloadProgressPct, base.DownloadProgressPct),
		CacheReady:             pickString(over.CacheReady, base.CacheReady),
		QuitConfirmMsg:         pickString(over.QuitConfirmMsg, base.QuitConfirmMsg),
		QuitConfirmHint:        pickString(over.QuitConfirmHint, base.QuitConfirmHint),
		RemotePlayTitle:        pickString(over.RemotePlayTitle, base.RemotePlayTitle),

		SetupWindowTitle: pickString(over.SetupWindowTitle, base.SetupWindowTitle),
		SetupLangTitle: pickString(over.SetupLangTitle, base.SetupLangTitle),
		SetupLangKeys:  pickString(over.SetupLangKeys, base.SetupLangKeys),
		SetupStep1Fmt:    pickString(over.SetupStep1Fmt, base.SetupStep1Fmt),
		SetupStep2:       pickString(over.SetupStep2, base.SetupStep2),
		SetupStep3:       pickString(over.SetupStep3, base.SetupStep3),

		RemoteWebTitlePlay:         pickString(over.RemoteWebTitlePlay, base.RemoteWebTitlePlay),
		RemoteWebTitlePIN:          pickString(over.RemoteWebTitlePIN, base.RemoteWebTitlePIN),
		RemoteWebTitleSetup:        pickString(over.RemoteWebTitleSetup, base.RemoteWebTitleSetup),
		RemoteWebPlayHeading:       pickString(over.RemoteWebPlayHeading, base.RemoteWebPlayHeading),
		RemoteWebPlayHint:          pickString(over.RemoteWebPlayHint, base.RemoteWebPlayHint),
		RemoteWebURLLabel:          pickString(over.RemoteWebURLLabel, base.RemoteWebURLLabel),
		RemoteWebMenuHeading:       pickString(over.RemoteWebMenuHeading, base.RemoteWebMenuHeading),
		RemoteWebMenuHint:          pickString(over.RemoteWebMenuHint, base.RemoteWebMenuHint),
		RemoteWebMenuBack:          pickString(over.RemoteWebMenuBack, base.RemoteWebMenuBack),
		RemoteWebMenuHome:          pickString(over.RemoteWebMenuHome, base.RemoteWebMenuHome),
		RemoteWebMenuBusy:          pickString(over.RemoteWebMenuBusy, base.RemoteWebMenuBusy),
		RemoteWebMenuLoading:       pickString(over.RemoteWebMenuLoading, base.RemoteWebMenuLoading),
		RemoteWebOpenMenuHeading:   pickString(over.RemoteWebOpenMenuHeading, base.RemoteWebOpenMenuHeading),
		RemoteWebOpenMenuHint:      pickString(over.RemoteWebOpenMenuHint, base.RemoteWebOpenMenuHint),
		RemoteWebOpenMenuLabel:     pickString(over.RemoteWebOpenMenuLabel, base.RemoteWebOpenMenuLabel),
		RemoteWebPlaybackHeading:   pickString(over.RemoteWebPlaybackHeading, base.RemoteWebPlaybackHeading),
		RemoteWebPlaybackHint:      pickString(over.RemoteWebPlaybackHint, base.RemoteWebPlaybackHint),
		RemoteWebPlaybackClose:     pickString(over.RemoteWebPlaybackClose, base.RemoteWebPlaybackClose),
		RemoteWebLegendSummary:     pickString(over.RemoteWebLegendSummary, base.RemoteWebLegendSummary),
		RemoteWebLegendLoading:     pickString(over.RemoteWebLegendLoading, base.RemoteWebLegendLoading),
		RemoteWebLegendCountFmt:    pickString(over.RemoteWebLegendCountFmt, base.RemoteWebLegendCountFmt),
		RemoteWebLegendFailed:      pickString(over.RemoteWebLegendFailed, base.RemoteWebLegendFailed),
		RemoteWebStatusSending:     pickString(over.RemoteWebStatusSending, base.RemoteWebStatusSending),
		RemoteWebStatusQueued:      pickString(over.RemoteWebStatusQueued, base.RemoteWebStatusQueued),
		RemoteWebStatusStopping:    pickString(over.RemoteWebStatusStopping, base.RemoteWebStatusStopping),
		RemoteWebStatusError:       pickString(over.RemoteWebStatusError, base.RemoteWebStatusError),
		RemoteWebPinHint:           pickString(over.RemoteWebPinHint, base.RemoteWebPinHint),
		RemoteWebPinSubmit:         pickString(over.RemoteWebPinSubmit, base.RemoteWebPinSubmit),
		RemoteWebLangPickTitle:     pickString(over.RemoteWebLangPickTitle, base.RemoteWebLangPickTitle),
		RemoteWebLangPickHint:      pickString(over.RemoteWebLangPickHint, base.RemoteWebLangPickHint),
		RemoteWebSetupHeading:      pickString(over.RemoteWebSetupHeading, base.RemoteWebSetupHeading),
		RemoteWebSetupHint:         pickString(over.RemoteWebSetupHint, base.RemoteWebSetupHint),
		RemoteWebWifiSSIDLabel:     pickString(over.RemoteWebWifiSSIDLabel, base.RemoteWebWifiSSIDLabel),
		RemoteWebWifiPasswordLabel: pickString(over.RemoteWebWifiPasswordLabel, base.RemoteWebWifiPasswordLabel),
		RemoteWebWifiSubmit:        pickString(over.RemoteWebWifiSubmit, base.RemoteWebWifiSubmit),
		RemoteWebWifiEmptySSID:     pickString(over.RemoteWebWifiEmptySSID, base.RemoteWebWifiEmptySSID),
		RemoteWebWifiSaving:        pickString(over.RemoteWebWifiSaving, base.RemoteWebWifiSaving),
		RemoteWebWifiSaved:         pickString(over.RemoteWebWifiSaved, base.RemoteWebWifiSaved),
		RemoteWebWifiError:         pickString(over.RemoteWebWifiError, base.RemoteWebWifiError),
		RemoteWebPinEmpty:          pickString(over.RemoteWebPinEmpty, base.RemoteWebPinEmpty),
		RemoteWebPinChecking:       pickString(over.RemoteWebPinChecking, base.RemoteWebPinChecking),
		RemoteWebPinWrong:          pickString(over.RemoteWebPinWrong, base.RemoteWebPinWrong),
		RemoteWebPinOk:             pickString(over.RemoteWebPinOk, base.RemoteWebPinOk),
		RemoteWebPinOfflineFmt:     pickString(over.RemoteWebPinOfflineFmt, base.RemoteWebPinOfflineFmt),
		RemoteWebExtractorNoYtdlp:  pickString(over.RemoteWebExtractorNoYtdlp, base.RemoteWebExtractorNoYtdlp),
		RemoteWebExtractorListFail: pickString(over.RemoteWebExtractorListFail, base.RemoteWebExtractorListFail),
	}
}

func pickString(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// primaryLangFromEnv: LAUNCHER_LANG (uk|en|ua), then LC_ALL / LC_MESSAGES / LANG / LANGUAGE; default en.
func primaryLangFromEnv() string {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("LAUNCHER_LANG"))); v != "" {
		return normalizeLang(v)
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if tag := localeTag(os.Getenv(key)); tag != "" {
			if lang := normalizeLang(tag); lang != "" {
				return lang
			}
		}
	}
	return "en"
}

func normalizeLang(v string) string {
	if code, ok := canonicalLangCode(v); ok {
		return code
	}
	return defaultLangCode()
}

func acceptLanguageHeader(lang string) string {
	lang = normalizeLang(lang)
	if lang == "en" {
		return "en"
	}
	return lang + ",en;q=0.9"
}
