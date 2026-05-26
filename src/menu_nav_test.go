package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMenuSourcesEqual(t *testing.T) {
	t.Parallel()
	cases := []struct {
		a, b string
		want bool
	}{
		{"menu.json", "menu.json", true},
		{" menu.json ", "menu.json", true},
		{"/tmp/a/menu.json", "/tmp/a/menu.json", true},
		{"https://example.com/m.json", "https://example.com/m.json", true},
		{"https://example.com/a.json", "https://example.com/b.json", false},
		{"menu.json", "other.json", false},
	}
	for _, tc := range cases {
		if got := menuSourcesEqual(tc.a, tc.b); got != tc.want {
			t.Errorf("menuSourcesEqual(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestMenuNavigatorReset(t *testing.T) {
	t.Parallel()
	nav := newMenuNavigator(menuConfig{Title: "root"}, "a.json")
	nav.Push(menuConfig{Title: "sub"}, "b.json")
	nav.Reset(menuConfig{Title: "new"}, "https://example.com/menu.json")
	if len(nav.entries) != 1 {
		t.Fatalf("stack len = %d, want 1", len(nav.entries))
	}
	if nav.CurrentSource() != "https://example.com/menu.json" {
		t.Fatalf("source = %q", nav.CurrentSource())
	}
	if nav.Current().Title != "new" {
		t.Fatalf("title = %q", nav.Current().Title)
	}
	if nav.CanBack() {
		t.Fatal("expected no back after reset")
	}
	if !nav.CanHome() {
		t.Fatal("expected home after reset away from bootstrap")
	}
}

func TestMenuNavigatorGoHome(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	rootPath := filepath.Join(dir, "menu.json")
	remotePath := filepath.Join(dir, "remote.json")
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(rootPath, `{"title":"root","type":"menu","items":[{"title":"A","url":"a.json"}]}`)
	write(remotePath, `{"title":"remote","type":"menu","items":[{"title":"B","url":"b.json"}]}`)
	root, err := loadMenuConfig(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	remote, err := loadMenuConfig(remotePath)
	if err != nil {
		t.Fatal(err)
	}
	nav := newMenuNavigator(root, rootPath)
	nav.Reset(remote, remotePath)
	if !nav.CanHome() {
		t.Fatal("expected CanHome on replaced menu")
	}
	if err := nav.GoHome(); err != nil {
		t.Fatalf("GoHome: %v", err)
	}
	if nav.Current().Title != "root" {
		t.Fatalf("title = %q, want root", nav.Current().Title)
	}
	if nav.CanHome() {
		t.Fatal("expected no home on bootstrap")
	}
}

func TestOpenNavigationTruncatesToEarlierHistory(t *testing.T) {
	t.Parallel()
	root := menuConfig{Title: "root"}
	sub := menuConfig{Title: "sub"}
	deep := menuConfig{Title: "deep"}
	nav := newMenuNavigator(root, "content/menu.json")
	nav.Push(sub, "content/videos/menu.json")
	nav.Push(deep, "content/nes/menu.json")
	if len(nav.entries) != 3 {
		t.Fatalf("stack len = %d, want 3", len(nav.entries))
	}
	if reused := nav.OpenNavigation(menuConfig{Title: "ignored"}, "content/menu.json"); !reused {
		t.Fatal("OpenNavigation(content/menu.json) should reuse history")
	}
	if len(nav.entries) != 1 {
		t.Fatalf("stack len = %d, want 1", len(nav.entries))
	}
	if nav.Current().Title != "root" {
		t.Fatalf("current title = %q, want root", nav.Current().Title)
	}
}

func TestOpenNavigationTruncatesToMiddleHistory(t *testing.T) {
	t.Parallel()
	root := menuConfig{Title: "root"}
	sub := menuConfig{Title: "sub"}
	deep := menuConfig{Title: "deep"}
	nav := newMenuNavigator(root, "content/menu.json")
	nav.Push(sub, "content/videos/menu.json")
	nav.Push(deep, "content/nes/menu.json")
	if reused := nav.OpenNavigation(menuConfig{Title: "ignored"}, "content/videos/menu.json"); !reused {
		t.Fatal("OpenNavigation(content/videos/menu.json) should reuse history")
	}
	if len(nav.entries) != 2 {
		t.Fatalf("stack len = %d, want 2", len(nav.entries))
	}
	if nav.Current().Title != "sub" {
		t.Fatalf("current title = %q, want sub", nav.Current().Title)
	}
}

func TestOpenNavigationNoOpOnCurrentSource(t *testing.T) {
	t.Parallel()
	root := menuConfig{Title: "root"}
	sub := menuConfig{Title: "sub"}
	nav := newMenuNavigator(root, "content/menu.json")
	nav.Push(sub, "content/videos/menu.json")
	if reused := nav.OpenNavigation(menuConfig{Title: "new"}, "content/videos/menu.json"); !reused {
		t.Fatal("same source as current should count as reused history")
	}
	if len(nav.entries) != 2 || nav.Current().Title != "sub" {
		t.Fatalf("stack should be unchanged, got len=%d title=%q", len(nav.entries), nav.Current().Title)
	}
}

func TestMenuNavigatorReloadCurrent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "menu.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"title":"v1","type":"menu","items":[{"title":"A","url":"a.json"}]}`)
	cfg, err := loadMenuConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	nav := newMenuNavigator(cfg, path)
	st := nav.CurrentState()
	st.Sel = 0
	write(`{"title":"v2","type":"menu","items":[{"title":"B","url":"b.json"},{"title":"C","url":"c.json"}]}`)
	if err := nav.ReloadCurrent(); err != nil {
		t.Fatalf("ReloadCurrent: %v", err)
	}
	if nav.Current().Title != "v2" {
		t.Fatalf("title = %q, want v2", nav.Current().Title)
	}
	if len(nav.Current().Items) != 2 {
		t.Fatalf("items = %d, want 2", len(nav.Current().Items))
	}
	if st.Sel != 0 {
		t.Fatalf("Sel = %d, want 0 (clamped)", st.Sel)
	}
	st.Sel = 5
	write(`{"title":"v3","type":"menu","items":[{"title":"Only","url":"x.json"}]}`)
	if err := nav.ReloadCurrent(); err != nil {
		t.Fatalf("ReloadCurrent: %v", err)
	}
	if st.Sel != 0 {
		t.Fatalf("Sel = %d, want 0 after shrink", st.Sel)
	}
}

func TestOpenNavigationPushesWhenNotInHistory(t *testing.T) {
	t.Parallel()
	root := menuConfig{Title: "root"}
	sub := menuConfig{Title: "sub"}
	nav := newMenuNavigator(root, "content/menu.json")
	if reused := nav.OpenNavigation(sub, "content/videos/menu.json"); reused {
		t.Fatal("OpenNavigation(content/videos/menu.json) should push")
	}
	if len(nav.entries) != 2 || nav.Current().Title != "sub" {
		t.Fatalf("stack = %d entries, current %q", len(nav.entries), nav.Current().Title)
	}
}
