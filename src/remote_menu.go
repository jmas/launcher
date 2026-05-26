package main

import (
	"context"
	"strings"

	"launcher-test/src/remoteserver"
)

func attachRemoteRunner(remote *remoteserver.Server, cancel context.CancelFunc, stopNotify chan<- struct{}) func() {
	if remote == nil {
		return func() {}
	}
	remote.SetRunnerPlaying(true)
	remote.RegisterStopCancel(func() {
		cancel()
		if stopNotify != nil {
			select {
			case stopNotify <- struct{}{}:
			default:
			}
		}
	})
	return func() {
		remote.UnregisterStopCancel()
		remote.SetRunnerPlaying(false)
	}
}

func menuViewForRemote(menu *menuConfig, menuSource string, st *launcherState, canNavBack, canNavHome bool) remoteserver.MenuView {
	items := make([]remoteserver.MenuItemView, len(menu.Items))
	for i, it := range menu.Items {
		items[i] = remoteserver.MenuItemView{
			Title:    strings.TrimSpace(it.Title),
			Subtitle: strings.TrimSpace(it.Subtitle),
		}
	}
	sel := st.Sel
	if sel < 0 {
		sel = 0
	}
	if sel >= len(items) {
		sel = len(items) - 1
	}
	return remoteserver.MenuView{
		Available: true,
		Title:     strings.TrimSpace(menu.Title),
		Subtitle:  strings.TrimSpace(menu.Subtitle),
		Source:    strings.TrimSpace(menuSource),
		CanBack:   canNavBack,
		CanHome:   canNavHome,
		Selected:  sel,
		Items:     items,
	}
}

// dispatchRemoteNav maps a remote nav request to a menuLoop action.
// ok is false when the request should be ignored (invalid index, empty URL banner set on st).
func dispatchRemoteNav(
	req remoteserver.NavRequest,
	st *launcherState,
	items []menuItem,
	n int,
	canNavBack bool,
	canNavHome bool,
	ui uiStrings,
) (action menuAction, navTarget string, ok bool) {
	switch req.Action {
	case remoteserver.NavBack:
		if canNavBack {
			return menuActionBack, "", true
		}
	case remoteserver.NavHome:
		if canNavHome {
			return menuActionHome, "", true
		}
	case remoteserver.NavSelect:
		if req.Index < 0 || req.Index >= n {
			return 0, "", false
		}
		st.Sel = req.Index
		st.digitPick.reset()
		st.Banner = ""
		link := strings.TrimSpace(items[req.Index].URL)
		if link == "" {
			st.Banner = ui.EmptyURL
			return 0, "", false
		}
		return menuActionOpenLink, link, true
	case remoteserver.NavOpenMenu:
		url := strings.TrimSpace(req.URL)
		if url == "" {
			return 0, "", false
		}
		return menuActionOpenMenu, url, true
	}
	return 0, "", false
}
