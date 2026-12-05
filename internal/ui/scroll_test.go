package ui

import "testing"

func TestEnsureScrollKeepsCursorVisible(t *testing.T) {
	if got := ensureScroll(0, 9, 5, 20); got != 5 {
		t.Fatalf("scroll down: got %d want 5", got)
	}
	if got := ensureScroll(5, 2, 5, 20); got != 2 {
		t.Fatalf("scroll up: got %d want 2", got)
	}
	if got := ensureScroll(3, 4, 5, 20); got != 3 {
		t.Fatalf("already visible: got %d want 3", got)
	}
	if got := ensureScroll(10, 0, 5, 4); got != 0 {
		t.Fatalf("short list: got %d want 0", got)
	}
}

func TestScrollToChangeBlockComfortBand(t *testing.T) {
	// visible=40 → topPad=10, bottomKeep=30
	if got := scrollToChangeBlock(0, 15, 100, 40); got != 0 {
		t.Fatalf("in band: got %d want 0", got)
	}
	if got := scrollToChangeBlock(0, 5, 100, 40); got != 0 {
		// 5 < topPad → soft-land at 25%; clamp keeps 0 near file start
		t.Fatalf("near top: got %d want 0", got)
	}
	if got := scrollToChangeBlock(0, 35, 100, 40); got != 25 {
		t.Fatalf("below 75%%: got %d want 25", got)
	}
	if got := scrollToChangeBlock(0, 50, 100, 40); got != 40 {
		t.Fatalf("off screen: got %d want 40", got)
	}
	if got := scrollToChangeBlock(20, 22, 100, 40); got != 12 {
		t.Fatalf("too high in view: got %d want 12", got)
	}
}

func TestWindowSlice(t *testing.T) {
	items := []int{0, 1, 2, 3, 4, 5}
	got := windowSlice(items, 2, 3)
	if len(got) != 3 || got[0] != 2 || got[2] != 4 {
		t.Fatalf("got %#v", got)
	}
}
