package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LangChoice is one selectable locale in setup mode (from langs/<code>.json).
type LangChoice struct {
	Code  string
	Label string
}

// listAvailableLangs scans langs/*.json; en is listed first when present.
func listAvailableLangs() ([]LangChoice, error) {
	dir := langsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("langs dir %q: %w", dir, err)
	}
	seen := make(map[string]struct{})
	var codes []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		code := strings.ToLower(strings.TrimSuffix(e.Name(), ".json"))
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		return nil, fmt.Errorf("langs dir %q: no *.json files", dir)
	}
	sort.Strings(codes)
	out := make([]LangChoice, 0, len(codes))
	for _, code := range codes {
		if code == "en" {
			continue
		}
		out = append(out, LangChoice{Code: code, Label: langDisplayLabel(code)})
	}
	if _, ok := seen["en"]; ok {
		out = append([]LangChoice{{Code: "en", Label: langDisplayLabel("en")}}, out...)
	}
	return out, nil
}

func langDisplayLabel(code string) string {
	ui, err := loadLangFile(code)
	if err == nil && strings.TrimSpace(ui.LocaleLabel) != "" {
		return ui.LocaleLabel
	}
	return strings.ToUpper(code)
}

func langFileExists(code string) bool {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "ua" {
		code = "uk"
	}
	if code == "" {
		return false
	}
	path := filepath.Join(langsDir(), code+".json")
	_, err := os.Stat(path)
	return err == nil
}

func canonicalLangCode(v string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return "", false
	}
	if v == "ua" {
		v = "uk"
	}
	if langFileExists(v) {
		return v, true
	}
	langs, err := listAvailableLangs()
	if err != nil {
		return "", false
	}
	for _, l := range langs {
		if strings.HasPrefix(v, l.Code) {
			return l.Code, true
		}
	}
	return "", false
}

func defaultLangCode() string {
	langs, err := listAvailableLangs()
	if err == nil {
		for _, l := range langs {
			if l.Code == "en" {
				return "en"
			}
		}
		if len(langs) > 0 {
			return langs[0].Code
		}
	}
	dir := langsDir()
	entries, err := os.ReadDir(dir)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			return strings.ToLower(strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	return "en"
}

func langChoiceIndex(choices []LangChoice, code string) int {
	code, ok := canonicalLangCode(code)
	if !ok {
		return 0
	}
	for i, c := range choices {
		if c.Code == code {
			return i
		}
	}
	return 0
}
