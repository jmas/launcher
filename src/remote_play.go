package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func writeRemoteVideoDescriptor(url, title string) (path string, cleanup func(), err error) {
	doc := map[string]string{
		"type":  "video",
		"url":   strings.TrimSpace(url),
		"title": strings.TrimSpace(title),
	}
	if doc["url"] == "" {
		return "", nil, fmt.Errorf("empty play URL")
	}
	if doc["title"] == "" {
		doc["title"] = "Remote"
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return "", nil, err
	}
	f, err := os.CreateTemp("", "launcher-remote-*.json")
	if err != nil {
		return "", nil, err
	}
	path = f.Name()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	return path, func() { _ = os.Remove(path) }, nil
}

func handleRemotePlayURL(p openLinkParams, url string) bool {
	localDesc, cleanup, err := writeRemoteVideoDescriptor(url, p.ui.RemotePlayTitle)
	if err != nil {
		p.st.openRunnerFailureAlert(runnerFailureAlert{
			Title:   p.ui.AlertTitle,
			Message: err.Error(),
		})
		return false
	}
	defer cleanup()

	itemLabel := strings.TrimSpace(url)
	if len(itemLabel) > 48 {
		itemLabel = itemLabel[:45] + "…"
	}
	var didHide bool
	hooks := runnerExecHooks{
		onHide: func() bool {
			didHide = hideLauncherForRunner("video")
			return didHide
		},
	}
	if !p.closeBeforeRunner {
		hooks.statusUI = &runnerStatusUI{menu: p.menu, backdrop: p.backdrop, fonts: p.uiFonts, ui: p.ui}
	}
	return runRunnerForMenuItem(runnerItemParams{
		kind:              "video",
		docPath:           localDesc,
		itemLabel:         itemLabel,
		menu:              p.menu,
		menuSource:        p.menuSource,
		icons:             p.icons,
		nav:               p.nav,
		st:                p.st,
		ui:                p.ui,
		uiFonts:           p.uiFonts,
		backdrop:          p.backdrop,
		closeBeforeRunner: p.closeBeforeRunner,
		reloadMenuAssets:  p.reloadMenuAssets,
		loadMenuFont:      p.loadMenuFont,
		hooks:             hooks,
		didHide:           &didHide,
		remote:            p.remote,
		qr:                p.qr,
	})
}
