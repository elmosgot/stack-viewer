package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestOnDiffAppliesLastLanding(t *testing.T) {
	model := New("/tmp")
	model.height = 6
	model.diffLanding = landLastBlock
	msg := diffMsg{
		seq:  model.diffSeq,
		rows: landingRows(),
	}
	next, _ := model.onDiff(msg)
	got := next.(Model)
	display := diff.DisplayRows(msg.rows, false)
	want := scrollToChangeBlock(
		0, diff.LastChangeBlock(display), len(display), got.diffVisibleRows(),
	)
	if got.diffScroll != want {
		t.Fatalf("scroll=%d want %d", got.diffScroll, want)
	}
	if got.diffLanding != landTop {
		t.Fatalf("landing=%v want top", got.diffLanding)
	}
	if got.changeBlockIdx != 1 {
		t.Fatalf("blockIdx=%d want 1", got.changeBlockIdx)
	}
}

func TestOnDiffDefaultLandingTop(t *testing.T) {
	model := New("/tmp")
	model.height = 20
	model.diffLanding = landTop
	msg := diffMsg{
		seq: model.diffSeq,
		rows: []diff.Row{
			rowPair(diff.KindRemoved, "x", diff.KindAdded, "y"),
		},
	}
	next, _ := model.onDiff(msg)
	got := next.(Model)
	if got.diffScroll != 0 {
		t.Fatalf("scroll=%d want 0", got.diffScroll)
	}
}

func TestOnDiffLandingKeepsEarlyBlockUnscrolled(t *testing.T) {
	model := New("/tmp")
	model.height = 40
	model.diffLanding = landTop
	model.diffScroll = 0
	rows := make([]diff.Row, 0, 20)
	for i := 0; i < 12; i++ {
		rows = append(rows, rowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"))
	}
	rows = append(rows, rowPair(diff.KindRemoved, "x", diff.KindAdded, "y"))
	msg := diffMsg{seq: model.diffSeq, rows: rows}
	next, _ := model.onDiff(msg)
	got := next.(Model)
	if got.diffScroll != 0 {
		t.Fatalf("scroll=%d want 0 (first change already in comfort band)", got.diffScroll)
	}
	if got.changeBlockIdx != 0 {
		t.Fatalf("blockIdx=%d want 0", got.changeBlockIdx)
	}
}

func landingRows() []diff.Row {
	return []diff.Row{
		rowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"),
		rowPair(diff.KindRemoved, "x", diff.KindAdded, "y"),
		rowPair(diff.KindUnchanged, "b", diff.KindUnchanged, "b"),
		rowPair(diff.KindRemoved, "u", diff.KindAdded, "v"),
	}
}

func rowPair(leftKind diff.SegmentKind, leftText string, rightKind diff.SegmentKind, rightText string) diff.Row {
	return diff.Row{
		Left:  []diff.Segment{{Kind: leftKind, Text: leftText}},
		Right: []diff.Segment{{Kind: rightKind, Text: rightText}},
	}
}
