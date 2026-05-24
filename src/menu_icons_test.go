package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDescriptorIconFromRaw(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"type":"nes_game","icon":"../images/icons/snake.jpg","url":"https://example.com/a.nes"}`)
	got := descriptorIconFromRaw("/proj/content/nes/remote-snake.json", raw)
	want := filepath.Join("/proj/content/images/icons", "snake.jpg")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAppendUniqueInt(t *testing.T) {
	t.Parallel()
	s := appendUniqueInt([]int{1, 2}, 2)
	if len(s) != 2 {
		t.Fatalf("len = %d, want 2", len(s))
	}
	s = appendUniqueInt(s, 3)
	if len(s) != 3 {
		t.Fatalf("len = %d, want 3", len(s))
	}
}

func TestMenuIconsSharedSourceRegistersAllSlots(t *testing.T) {
	t.Parallel()
	m := newMenuIcons(4)
	src := "/tmp/shared-icon.jpg"
	asp := IconAspectSquare()
	m.enqueueIconLoad(src, 1, asp, 144)
	m.enqueueIconLoad(src, 3, asp, 144)
	key := iconLoadKey(src, asp)
	if len(m.slotsBySrc[key]) != 2 {
		t.Fatalf("slots = %v, want [1 3]", m.slotsBySrc[key])
	}
	if len(m.loading) != 1 {
		t.Fatalf("loading count = %d, want 1", len(m.loading))
	}
}

func TestMenuIconsDescriptorIconFallback(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	nesDir := filepath.Join(dir, "nes")
	iconDir := filepath.Join(dir, "images", "icons")
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(nesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	iconPath := filepath.Join(iconDir, "game.jpg")
	if err := os.WriteFile(iconPath, []byte{0xff, 0xd8, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	descPath := filepath.Join(nesDir, "remote.json")
	if err := os.WriteFile(descPath, []byte(`{
  "type": "nes_game",
  "icon": "../images/icons/game.jpg",
  "url": "https://example.com/game.nes",
  "downloadable": true
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	menuPath := filepath.Join(nesDir, "menu.json")
	if err := os.WriteFile(menuPath, []byte(`{
  "title": "NES",
  "type": "menu",
  "items": [{"title": "Remote", "url": "remote.json"}]
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newMenuIcons(1)
	menuCfg := menuConfig{Title: "NES", Type: "menu"}
	lay := menuLayout{ThumbSize: 72, RowH: 88, ThumbPad: 8}
	m.queueMenuItemIcon(&menuCfg, menuPath, menuItem{Title: "Remote", URL: "remote.json"}, 0, IconAspectSquare(), iconBakeBasePx(lay, IconAspectSquare()))
	descKey := "desc|" + descPath
	if len(m.slotsByDesc[descKey]) != 1 {
		t.Fatalf("desc slots = %v", m.slotsByDesc[descKey])
	}
}
