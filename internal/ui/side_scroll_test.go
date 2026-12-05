package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestScrollRightOnlyHoldsLeft(t *testing.T) {
	model := sideScrollFixture(80)
	model.diffScroll = 2
	got := model.scrollRightOnly(3)
	if got.diffScroll != 2 {
		t.Fatalf("left moved: %d", got.diffScroll)
	}
	if got.rightOffset != 3 {
		t.Fatalf("rightOffset=%d want 3", got.rightOffset)
	}
}

func TestScrollLeftOnlyHoldsRight(t *testing.T) {
	model := sideScrollFixture(80)
	model.diffScroll = 5
	model.rightOffset = 2
	rightAbs := model.diffScroll + model.rightOffset
	got := model.scrollLeftOnly(3)
	if got.diffScroll != 8 {
		t.Fatalf("left=%d want 8", got.diffScroll)
	}
	if got.diffScroll+got.rightOffset != rightAbs {
		t.Fatalf("right abs=%d want %d", got.diffScroll+got.rightOffset, rightAbs)
	}
}

func TestScrollDiffKeepsOffset(t *testing.T) {
	model := sideScrollFixture(80)
	model.diffScroll = 2
	model.rightOffset = 4
	got := model.scrollDiff(2)
	if got.diffScroll != 4 || got.rightOffset != 4 {
		t.Fatalf("scroll=%d offset=%d", got.diffScroll, got.rightOffset)
	}
}

func TestRealignAndNavResetOffset(t *testing.T) {
	model := sideScrollFixture(20)
	model.focus = focusDiff
	model.rightOffset = 5
	got, _ := model.onRealignKey()
	if got.(Model).rightOffset != 0 {
		t.Fatal("realign")
	}
	model = changeBlockFixture()
	model.rightOffset = 5
	model.changeBlockIdx = 0
	got, _ = model.jumpNextBlock()
	if got.(Model).rightOffset != 0 {
		t.Fatal("n should realign")
	}
	model.rightOffset = 5
	model.files = []source.FileInfo{
		{Path: "a.go", Status: source.StatusModify},
		{Path: "b.go", Status: source.StatusModify},
	}
	got, _ = model.moveFile(1)
	if got.(Model).rightOffset != 0 {
		t.Fatal("file switch should realign")
	}
}

func TestSideScrollClamps(t *testing.T) {
	model := sideScrollFixture(10)
	model.width, model.height = 80, 14
	got := model.scrollRightOnly(100)
	maxScroll := 10 - got.diffVisibleRows()
	if maxScroll < 0 {
		maxScroll = 0
	}
	if got.diffScroll+got.rightOffset != maxScroll {
		t.Fatalf("right abs=%d want %d", got.diffScroll+got.rightOffset, maxScroll)
	}
}

func TestSideScrollIgnoredForAddedFile(t *testing.T) {
	model := sideScrollFixture(20)
	model.files = []source.FileInfo{{Path: "new.go", Status: source.StatusAdd}}
	got := model.scrollRightOnly(2)
	if got.rightOffset != 0 {
		t.Fatalf("added file offset=%d", got.rightOffset)
	}
}

func TestSideScrollKeyBindings(t *testing.T) {
	model := sideScrollFixture(80)
	model.focus = focusDiff
	model.diffScroll = 5
	got, _ := model.onKey(keyMsg("alt+up"))
	if got.(Model).rightOffset != -1 {
		t.Fatalf("alt+up offset=%d", got.(Model).rightOffset)
	}
	model = sideScrollFixture(80)
	model.focus = focusDiff
	model.diffScroll = 4
	got, _ = model.onKey(keyMsg("alt+shift+down"))
	m := got.(Model)
	if m.diffScroll != 5 || m.diffScroll+m.rightOffset != 4 {
		t.Fatalf("alt+shift+down scroll=%d abs=%d", m.diffScroll, m.diffScroll+m.rightOffset)
	}
}
