package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestEscRestoresAfterCrossFileMove(t *testing.T) {
	model := movesFixture()
	model.height = 10 // keep viewport smaller than collapsed display
	model.diffScroll = 2
	model.rightOffset = 1
	model.changeBlockIdx = 0
	next, _ := model.jumpMoved()
	got := next.(Model)
	got.crossPeer = &crossPeer{path: "b.go", holdLeft: true}
	back, cmd := got.onEscKey()
	restored := back.(Model)
	if cmd != nil {
		t.Fatal("same-file esc should not reload")
	}
	if restored.fileIdx != 0 {
		t.Fatalf("fileIdx=%d", restored.fileIdx)
	}
	if restored.crossPeer != nil {
		t.Fatal("crossPeer should clear")
	}
	if restored.diffScroll != 2 || restored.rightOffset != 1 || restored.changeBlockIdx != 0 {
		t.Fatalf("scroll=%d offset=%d block=%d",
			restored.diffScroll, restored.rightOffset, restored.changeBlockIdx)
	}
	if len(restored.moveStack) != 0 {
		t.Fatal("stack should be empty after pop")
	}
}

func TestOnCrossPeerAligns(t *testing.T) {
	model := movesFixture()
	model.pushMoveReturn()
	model.crossSeq = 1
	rows := []diff.Row{
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "pad"}}, RightLine: 4},
		{
			Right:     []diff.Segment{{Kind: diff.KindAdded, Text: "func moved() {"}},
			RightLine: 5, MovedRight: true,
		},
	}
	next, _ := model.onCrossPeer(crossPeerMsg{
		seq: 1, path: "b.go", status: source.StatusModify, rows: rows,
		holdLeft: true, fromLine: 2, landLine: 5, landSide: moves.SideAdded,
	})
	got := next.(Model)
	if got.crossPeer == nil || got.crossPeer.path != "b.go" {
		t.Fatalf("peer=%v", got.crossPeer)
	}
	if !got.crossPeer.holdLeft {
		t.Fatal("expected holdLeft")
	}
	if got.fileIdx != 0 {
		t.Fatalf("fileIdx=%d", got.fileIdx)
	}
	painted := got.paintDiffWindow(80, 4)
	if painted == "" {
		t.Fatal("expected painted cross window")
	}
}

func TestApplyMoveReturnClamps(t *testing.T) {
	model := movesFixture()
	model.height = 12
	rows := make([]diff.Row, 40)
	for i := range rows {
		rows[i] = diff.Row{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "x"}},
			LeftLine: i + 1, MovedLeft: true,
		}
	}
	model.diffRows = rows
	got := model.applyMoveReturn(moveReturn{
		path: "a.go", fileIdx: 0, diffScroll: 5, rightOffset: 2, changeBlockIdx: 0,
	})
	if got.diffScroll != 5 || got.rightOffset != 2 || got.changeBlockIdx != 0 {
		t.Fatalf("scroll=%d offset=%d block=%d", got.diffScroll, got.rightOffset, got.changeBlockIdx)
	}
}

func TestOnDiffAppliesPendingRestore(t *testing.T) {
	model := movesFixture()
	model.height = 12
	model.diffSeq = 1
	model.pendingRestore = &moveReturn{
		path: "a.go", fileIdx: 0, diffScroll: 4, rightOffset: 1, changeBlockIdx: 1,
	}
	rows := make([]diff.Row, 40)
	for i := range rows {
		rows[i] = diff.Row{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "x"}},
			LeftLine: i + 1,
		}
	}
	next, _ := model.onDiff(diffMsg{seq: 1, rows: rows})
	got := next.(Model)
	if got.pendingRestore != nil {
		t.Fatal("pendingRestore should clear")
	}
	if got.diffScroll != 4 || got.rightOffset != 1 || got.changeBlockIdx != 1 {
		t.Fatalf("scroll=%d offset=%d block=%d", got.diffScroll, got.rightOffset, got.changeBlockIdx)
	}
}
