package main

import (
	"testing"

	"launcher-test/src/remoteserver"
)

func TestDispatchRemoteNavSelect(t *testing.T) {
	ui := uiStrings{EmptyURL: "empty"}
	st := &launcherState{}
	items := []menuItem{{Title: "A", URL: "a.json"}, {Title: "B", URL: ""}}
	act, target, ok := dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavSelect, Index: 0}, st, items, 2, false, false, ui)
	if !ok || act != menuActionOpenLink || target != "a.json" || st.Sel != 0 {
		t.Fatalf("select 0: act=%v target=%q sel=%d", act, target, st.Sel)
	}
	_, _, ok = dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavSelect, Index: 1}, st, items, 2, false, false, ui)
	if ok || st.Banner != ui.EmptyURL {
		t.Fatalf("empty url: ok=%v banner=%q", ok, st.Banner)
	}
	_, _, ok = dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavSelect, Index: 9}, st, items, 2, false, false, ui)
	if ok {
		t.Fatal("out of range should not ok")
	}
}

func TestDispatchRemoteNavBackAndOpen(t *testing.T) {
	ui := uiStrings{}
	st := &launcherState{}
	items := []menuItem{{URL: "x"}}
	act, _, ok := dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavBack}, st, items, 1, true, false, ui)
	if !ok || act != menuActionBack {
		t.Fatalf("back: act=%v ok=%v", act, ok)
	}
	_, _, ok = dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavBack}, st, items, 1, false, false, ui)
	if ok {
		t.Fatal("back without history")
	}
	act, _, ok = dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavHome}, st, items, 1, false, true, ui)
	if !ok || act != menuActionHome {
		t.Fatalf("home: act=%v ok=%v", act, ok)
	}
	_, _, ok = dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavHome}, st, items, 1, false, false, ui)
	if ok {
		t.Fatal("home when already at bootstrap")
	}
	act, target, ok := dispatchRemoteNav(remoteserver.NavRequest{Action: remoteserver.NavOpenMenu, URL: "https://h/m.json"}, st, items, 1, false, false, ui)
	if !ok || act != menuActionOpenMenu || target != "https://h/m.json" {
		t.Fatalf("open menu: act=%v target=%q ok=%v", act, target, ok)
	}
}
