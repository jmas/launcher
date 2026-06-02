package main

import "testing"

func TestTickMenuSideHoldRequiresDuration(t *testing.T) {
	var side menuSideHold
	if tickMenuSideHold(&side, true, 1.0, 0.45) {
		t.Fatal("should not fire before hold duration")
	}
	if !tickMenuSideHold(&side, true, 1.46, 0.45) {
		t.Fatal("should fire after hold duration")
	}
	if tickMenuSideHold(&side, true, 2.0, 0.45) {
		t.Fatal("should fire only once while held")
	}
}

func TestTickMenuSideHoldResetsOnRelease(t *testing.T) {
	var side menuSideHold
	tickMenuSideHold(&side, true, 1.0, 0.45)
	tickMenuSideHold(&side, false, 1.1, 0.45)
	if side.start != 0 || side.fired {
		t.Fatalf("expected reset hold state, got %+v", side)
	}
	if tickMenuSideHold(&side, true, 1.2, 0.45) {
		t.Fatal("short press after release should not fire")
	}
}
