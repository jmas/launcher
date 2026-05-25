package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// uiStrings — UI copy loaded from langs/*.json (flat JSON for Crowdin, Lokalise, etc.).
type uiStrings struct {
	WindowTitle   string `json:"window_title"`
	MenuHelpline           string `json:"menu_helpline"`
	MenuRefreshFailedFmt   string `json:"menu_refresh_failed_fmt"`
	DigitPickFmt  string `json:"digit_pick_fmt"`
	ItemCountFmt  string `json:"item_count_fmt"`
	legacyCountFmt string `json:"video_count_fmt"` // legacy key
	AlertTitle            string `json:"alert_title"`
	AlertDismiss          string `json:"alert_dismiss"`
	RunnerMissing         string `json:"runner_missing"`
	RunnerFailedTitle     string `json:"runner_failed_title"`
	RunnerFailedGeneric   string `json:"runner_failed_generic"`
	RunnerExitUnexpected  string `json:"runner_exit_unexpected"`
	RunnerLauncherTimeout string `json:"runner_launcher_timeout"`
	RunnerStartFailed     string `json:"runner_start_failed"`
	RunnerBadUsage        string `json:"runner_bad_usage"`
	LinkOpenFailed        string `json:"link_open_failed"`
	LinkInvalidType       string `json:"link_invalid_type"`
	legacyLinkUnknownType string `json:"link_unknown_type"`
	LinkEmptyMenu         string `json:"link_empty_menu"`
	LinkNetwork           string `json:"link_network"`
	BannerDismiss          string `json:"banner_dismiss"` // legacy → alert_dismiss
	DigitItemNotFoundFmt   string `json:"digit_item_not_found_fmt"`
	EmptyURL               string `json:"empty_url"`
	PrepCancelHint         string `json:"prep_cancel_hint"`
	DownloadProgress       string `json:"download_progress"`
	DownloadProgressPct    string `json:"download_progress_pct"`
	CacheReady             string `json:"cache_ready"`
	QuitConfirmMsg         string `json:"quit_confirm_msg"`
	QuitConfirmHint        string `json:"quit_confirm_hint"`
	RemotePlayTitle        string `json:"remote_play_title"`
	RemotePanelCaption     string `json:"remote_panel_caption"`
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

// langsDir — каталог з en.json, uk.json тощо. LAUNCHER_LANGS_DIR; інакше langs/ біля exe; інакше langs/ (cwd).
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
	applyLegacyLangKeys(&s)
	if strings.TrimSpace(s.AlertTitle) == "" {
		s.AlertTitle = "Error"
	}
	if strings.TrimSpace(s.AlertDismiss) == "" {
		s.AlertDismiss = pickString(s.BannerDismiss, "(Esc/← or Enter/→ — dismiss)")
	}
	if strings.TrimSpace(s.RunnerMissing) == "" {
		s.RunnerMissing = `No runner for %q (expected runners/%s.sh)`
	}
	finalizeUIStrings(&s)
	return s, nil
}

func applyLegacyLangKeys(s *uiStrings) {
	if strings.TrimSpace(s.ItemCountFmt) == "" {
		s.ItemCountFmt = s.legacyCountFmt
	}
	if strings.TrimSpace(s.LinkInvalidType) == "" {
		s.LinkInvalidType = s.legacyLinkUnknownType
	}
}

func defaultRunnerStrings(s *uiStrings) {
	if strings.TrimSpace(s.ItemCountFmt) == "" {
		s.ItemCountFmt = "%d / %d"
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
	if strings.TrimSpace(s.DownloadProgress) == "" {
		s.DownloadProgress = "Downloading…"
	}
	if strings.TrimSpace(s.DownloadProgressPct) == "" {
		s.DownloadProgressPct = "Downloading… %d%%"
	}
	if strings.TrimSpace(s.CacheReady) == "" {
		s.CacheReady = "Ready (cached)"
	}
}

func finalizeUIStrings(s *uiStrings) {
	defaultRunnerStrings(s)
	if strings.TrimSpace(s.BannerDismiss) == "" {
		s.BannerDismiss = s.AlertDismiss
	}
}

func bannerDismissText(ui uiStrings) string {
	return pickString(ui.BannerDismiss, ui.AlertDismiss)
}

func mergeUIStrings(base, over uiStrings) uiStrings {
	return uiStrings{
		WindowTitle:           pickString(over.WindowTitle, base.WindowTitle),
		MenuHelpline:            pickString(over.MenuHelpline, base.MenuHelpline),
		MenuRefreshFailedFmt:    pickString(over.MenuRefreshFailedFmt, base.MenuRefreshFailedFmt),
		DigitPickFmt:            pickString(over.DigitPickFmt, base.DigitPickFmt),
		ItemCountFmt:          pickString(over.ItemCountFmt, pickString(over.legacyCountFmt, base.ItemCountFmt)),
		AlertTitle:            pickString(over.AlertTitle, base.AlertTitle),
		AlertDismiss:          pickString(over.AlertDismiss, base.AlertDismiss),
		RunnerMissing:         pickString(over.RunnerMissing, base.RunnerMissing),
		RunnerFailedTitle:     pickString(over.RunnerFailedTitle, base.RunnerFailedTitle),
		RunnerFailedGeneric:   pickString(over.RunnerFailedGeneric, base.RunnerFailedGeneric),
		RunnerExitUnexpected:  pickString(over.RunnerExitUnexpected, base.RunnerExitUnexpected),
		RunnerLauncherTimeout: pickString(over.RunnerLauncherTimeout, base.RunnerLauncherTimeout),
		RunnerStartFailed:     pickString(over.RunnerStartFailed, base.RunnerStartFailed),
		RunnerBadUsage:        pickString(over.RunnerBadUsage, base.RunnerBadUsage),
		LinkOpenFailed:        pickString(over.LinkOpenFailed, base.LinkOpenFailed),
		LinkInvalidType:       pickString(over.LinkInvalidType, pickString(over.legacyLinkUnknownType, base.LinkInvalidType)),
		LinkEmptyMenu:         pickString(over.LinkEmptyMenu, base.LinkEmptyMenu),
		LinkNetwork:           pickString(over.LinkNetwork, base.LinkNetwork),
		BannerDismiss:        pickString(over.BannerDismiss, base.BannerDismiss),
		DigitItemNotFoundFmt: pickString(over.DigitItemNotFoundFmt, base.DigitItemNotFoundFmt),
		EmptyURL:             pickString(over.EmptyURL, base.EmptyURL),
		PrepCancelHint:       pickString(over.PrepCancelHint, base.PrepCancelHint),
		DownloadProgress:     pickString(over.DownloadProgress, base.DownloadProgress),
		DownloadProgressPct:  pickString(over.DownloadProgressPct, base.DownloadProgressPct),
		CacheReady:           pickString(over.CacheReady, base.CacheReady),
		QuitConfirmMsg:       pickString(over.QuitConfirmMsg, base.QuitConfirmMsg),
		QuitConfirmHint:      pickString(over.QuitConfirmHint, base.QuitConfirmHint),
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
	switch {
	case strings.HasPrefix(v, "uk"), v == "ua":
		return "uk"
	case strings.HasPrefix(v, "en"):
		return "en"
	default:
		return "en"
	}
}

// acceptLanguageHeader returns an Accept-Language value for remote menu/descriptor requests.
func acceptLanguageHeader(lang string) string {
	switch normalizeLang(lang) {
	case "uk":
		return "uk,en;q=0.9"
	default:
		return "en"
	}
}
