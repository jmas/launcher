package remoteserver

import "testing"

func TestNavRequestFromJSON(t *testing.T) {
	req, err := navRequestFromJSON("select", 2, "")
	if err != "" || req.Action != NavSelect || req.Index != 2 {
		t.Fatalf("select: %+v err=%q", req, err)
	}
	req, err = navRequestFromJSON("back", 0, "")
	if err != "" || req.Action != NavBack {
		t.Fatalf("back: %+v err=%q", req, err)
	}
	req, err = navRequestFromJSON("home", 0, "")
	if err != "" || req.Action != NavHome {
		t.Fatalf("home: %+v err=%q", req, err)
	}
	req, err = navRequestFromJSON("open_menu", 0, "https://x/menu.json")
	if err != "" || req.Action != NavOpenMenu || req.URL != "https://x/menu.json" {
		t.Fatalf("open_menu: %+v err=%q", req, err)
	}
	if _, err := navRequestFromJSON("nope", 0, ""); err == "" {
		t.Fatal("expected error for unknown action")
	}
	if _, err := navRequestFromJSON("open_menu", 0, "ftp://x"); err == "" {
		t.Fatal("expected error for non-http url")
	}
}

func TestMenuSnapshotAvailable(t *testing.T) {
	var st menuState
	st.setAvailable(false)
	st.publish(MenuView{Title: "T", Items: []MenuItemView{{Title: "A"}}})
	v := st.snapshot()
	if v.Available {
		t.Fatal("expected unavailable snapshot")
	}
	if v.Title != "T" || len(v.Items) != 1 {
		t.Fatalf("snapshot: %+v", v)
	}
	st.setAvailable(true)
	v = st.snapshot()
	if !v.Available {
		t.Fatal("expected available")
	}
}
