package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
)

func TestJumpMovedAcrossFiles(t *testing.T) {
	model := movesFixture()
	next, cmd := model.jumpMoved()
	got := next.(Model)
	if got.fileIdx != 0 {
		t.Fatalf("fileIdx=%d want 0 (stay on current file)", got.fileIdx)
	}
	if got.pendingLand != nil {
		t.Fatalf("pendingLand should be nil, got %v", got.pendingLand)
	}
	if got.crossSeq != 1 {
		t.Fatalf("crossSeq=%d", got.crossSeq)
	}
	if got.status != "loading counterpart…" {
		t.Fatalf("status=%q", got.status)
	}
	if len(got.moveStack) != 1 || got.moveStack[0].path != "a.go" {
		t.Fatalf("stack=%v", got.moveStack)
	}
	if cmd == nil {
		t.Fatal("expected load peer cmd")
	}
}

func TestJumpMovedSameFile(t *testing.T) {
	model := movesFixture()
	model.changeBlockIdx = 1
	model.diffScroll = 0
	next, cmd := model.jumpMoved()
	got := next.(Model)
	if cmd != nil {
		t.Fatal("same-file jump should not load")
	}
	if got.fileIdx != 0 {
		t.Fatalf("fileIdx=%d", got.fileIdx)
	}
	if len(got.moveStack) != 1 {
		t.Fatalf("stack=%d", len(got.moveStack))
	}
	back, cmd := got.onEscKey()
	restored := back.(Model)
	if cmd != nil {
		t.Fatal("same-file esc should not reload")
	}
	if restored.diffScroll != 0 || restored.rightOffset != 0 {
		t.Fatalf("scroll=%d offset=%d", restored.diffScroll, restored.rightOffset)
	}
	display := diff.CollapseUnchanged(got.diffRows)
	leftIdx := diff.DisplayIndexForOldLine(display, 10)
	rightIdx := diff.DisplayIndexForNewLine(display, 40)
	wantScroll := scrollToChangeBlock(0, leftIdx, len(display), got.diffVisibleRows())
	if got.diffScroll != wantScroll {
		t.Fatalf("left scroll=%d want %d", got.diffScroll, wantScroll)
	}
	offsetInView := leftIdx - got.diffScroll
	wantRight := clampScroll(rightIdx-offsetInView, len(display), got.diffVisibleRows())
	if got.diffScroll+got.rightOffset != wantRight {
		t.Fatalf("right abs=%d want %d (offset=%d)", got.diffScroll+got.rightOffset, wantRight, got.rightOffset)
	}
	if got.rightOffset == 0 {
		t.Fatal("expected side offset for same-file move")
	}
}

func TestStaleMovesMsgIgnored(t *testing.T) {
	model := movesFixture()
	model.movesSeq = 3
	model.movesState = "indexing moves 1/2"
	next, _ := model.onMoves(movesMsg{
		seq: 2,
		index: moves.Index{
			Links: map[moves.Key]moves.Target{},
			Files: map[string]bool{"z.go": true},
		},
	})
	got := next.(Model)
	if got.moves.Files["z.go"] {
		t.Fatal("stale moves applied")
	}
	if got.movesState != "indexing moves 1/2" {
		t.Fatalf("state=%q", got.movesState)
	}
}

func TestOnMovesAnnotatesRows(t *testing.T) {
	model := movesFixture()
	model.diffRows[1].MovedLeft = false
	model.movesSeq = 1
	next, _ := model.onMoves(movesMsg{seq: 1, index: model.moves})
	got := next.(Model)
	if !got.diffRows[1].MovedLeft {
		t.Fatal("expected MovedLeft after annotate")
	}
}

func TestPendingLandOnDiff(t *testing.T) {
	model := movesFixture()
	model.fileIdx = 1
	land := moves.Target{Path: "b.go", Side: moves.SideAdded, Line: 5}
	model.pendingLand = &land
	model.diffSeq = 1
	rows := []diff.Row{
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "pad"}}, RightLine: 4},
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "func moved() {"}}, RightLine: 5},
	}
	next, _ := model.onDiff(diffMsg{seq: 1, rows: rows})
	got := next.(Model)
	if got.pendingLand != nil {
		t.Fatal("pendingLand should clear")
	}
	display := diff.CollapseUnchanged(got.diffRows)
	want := scrollToChangeBlock(0, 1, len(display), got.diffVisibleRows())
	if got.diffScroll != want {
		t.Fatalf("scroll=%d want %d", got.diffScroll, want)
	}
}

func TestMovedStatusText(t *testing.T) {
	model := movesFixture()
	got := model.movedStatusText()
	if got != "moved to b.go:5 (m)" {
		t.Fatalf("status=%q", got)
	}
}

func TestMovedStatusTextFuzzy(t *testing.T) {
	model := movesFixture()
	key := moves.Key{Path: "a.go", Side: moves.SideRemoved, Line: 2}
	target := model.moves.Links[key]
	target.Fuzzy = true
	model.moves.Links[key] = target
	got := model.movedStatusText()
	if got != "moved (edited) to b.go:5 (m)" {
		t.Fatalf("status=%q", got)
	}
}
