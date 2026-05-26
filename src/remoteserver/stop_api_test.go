package remoteserver

import "testing"

func TestMenuPlayingState(t *testing.T) {
	var st menuState
	st.setPlaying(true)
	v := st.snapshot()
	if !v.Playing {
		t.Fatal("expected playing in snapshot")
	}
	if st.playingActive() != true {
		t.Fatal("playingActive")
	}
	st.setPlaying(false)
	if st.playingActive() {
		t.Fatal("expected not playing")
	}
}
