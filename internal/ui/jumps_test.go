package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

const (
	pathA = "a.go"
	pathB = "b.go"
)

func TestJumpBlockIndexes(t *testing.T) {
	unchanged := diff.DisplayRow{
		Kind: "row",
		Row: diff.Row{
			Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: "a"}},
			Right: []diff.Segment{{Kind: diff.KindUnchanged, Text: "a"}},
		},
	}
	change := diff.DisplayRow{
		Kind: "row",
		Row: diff.Row{
			Left:  []diff.Segment{{Kind: diff.KindRemoved, Text: "x"}},
			Right: []diff.Segment{{Kind: diff.KindAdded, Text: "y"}},
		},
	}
	display := []diff.DisplayRow{unchanged, change, unchanged, change}
	if diff.NextChangeBlock(display, 0) != 1 {
		t.Fatal("next from 0")
	}
	if diff.NextChangeBlock(display, 1) != 3 {
		t.Fatal("next from 1")
	}
	if diff.PrevChangeBlock(display, 3) != 1 {
		t.Fatal("prev from 3")
	}
}

func TestJumpFileKeepsFocus(t *testing.T) {
	model := New("/tmp")
	model.focus = focusSources
	model.files = fileListTwo()
	model.fileIdx = 0
	model.height = 40
	next, _ := model.jumpFile(1)
	got, ok := next.(Model)
	if !ok {
		t.Fatal("expected Model")
	}
	if got.focus != focusDiff {
		t.Fatalf("focus=%v want diff", got.focus)
	}
	if got.fileIdx != 1 {
		t.Fatalf("fileIdx=%d want 1", got.fileIdx)
	}
}

func TestJumpFileUsesFoldersFirstOrder(t *testing.T) {
	// Git order: zzz.go, a/one.go, b/x.go — display order: a/one.go, b/x.go, zzz.go
	model := New("/tmp")
	model.focus = focusDiff
	model.height = 40
	model.files = []source.FileInfo{
		{Path: "zzz.go", Status: source.StatusModify},
		{Path: "a/one.go", Status: source.StatusModify},
		{Path: "b/x.go", Status: source.StatusModify},
	}
	model.fileIdx = 1 // a/one.go
	model.revealAndFocusFile(1)

	next, _ := model.jumpFile(1)
	got := next.(Model)
	if got.files[got.fileIdx].Path != "b/x.go" {
		t.Fatalf("] from a/one.go -> %q want b/x.go", got.files[got.fileIdx].Path)
	}

	next, _ = got.jumpFile(1)
	got = next.(Model)
	if got.files[got.fileIdx].Path != "zzz.go" {
		t.Fatalf("] from b/x.go -> %q want zzz.go", got.files[got.fileIdx].Path)
	}

	next, _ = got.jumpFile(1)
	got = next.(Model)
	if got.status != "last file" {
		t.Fatalf("status=%q want last file", got.status)
	}
	if got.files[got.fileIdx].Path != "zzz.go" {
		t.Fatalf("should stay on last display file, got %q", got.files[got.fileIdx].Path)
	}

	model.fileIdx = 1
	model.revealAndFocusFile(1)
	prev, _ := model.jumpFile(-1)
	got = prev.(Model)
	if got.status != "first file" {
		t.Fatalf("status=%q want first file at display start", got.status)
	}
}

func TestJumpNextBlockMovesToNextFile(t *testing.T) {
	model := baseJumpModel(0)
	next, _ := model.jumpNextBlock()
	got := next.(Model)
	if got.fileIdx != 1 {
		t.Fatalf("fileIdx=%d want 1", got.fileIdx)
	}
	if got.diffLanding != landFirstBlock {
		t.Fatalf("landing=%v want first", got.diffLanding)
	}
	if got.focus != focusDiff {
		t.Fatalf("focus=%v want diff", got.focus)
	}
}

func TestJumpPrevBlockMovesToPrevFile(t *testing.T) {
	model := baseJumpModel(1)
	next, _ := model.jumpPrevBlock()
	got := next.(Model)
	if got.fileIdx != 0 {
		t.Fatalf("fileIdx=%d want 0", got.fileIdx)
	}
	if got.diffLanding != landLastBlock {
		t.Fatalf("landing=%v want last", got.diffLanding)
	}
	if got.focus != focusDiff {
		t.Fatalf("focus=%v want diff", got.focus)
	}
}

func TestJumpNextBlockFromLastIndexMovesToNextFile(t *testing.T) {
	model := New("/tmp")
	model.focus = focusDiff
	model.files = fileListTwo()
	model.fileIdx = 0
	model.height = 8
	model.diffRows = []diff.Row{
		jumpRowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"),
		jumpRowPair(diff.KindRemoved, "x", diff.KindAdded, "y"),
		jumpRowPair(diff.KindRemoved, "u", diff.KindAdded, "v"),
	}
	model.changeBlockIdx = 0
	model.diffScroll = 0
	next, _ := model.jumpNextBlock()
	got := next.(Model)
	if got.fileIdx != 1 {
		t.Fatalf("fileIdx=%d want 1", got.fileIdx)
	}
	if got.diffLanding != landFirstBlock {
		t.Fatalf("landing=%v want first", got.diffLanding)
	}
}

func TestJumpNextBlockAdvancesIndex(t *testing.T) {
	model := New("/tmp")
	model.focus = focusDiff
	model.files = fileListTwo()
	model.fileIdx = 0
	model.height = 40
	model.diffRows = []diff.Row{
		jumpRowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"),
		jumpRowPair(diff.KindRemoved, "x", diff.KindAdded, "y"),
		jumpRowPair(diff.KindUnchanged, "b", diff.KindUnchanged, "b"),
		jumpRowPair(diff.KindRemoved, "u", diff.KindAdded, "v"),
	}
	model.changeBlockIdx = 0
	next, _ := model.jumpNextBlock()
	got := next.(Model)
	if got.changeBlockIdx != 1 {
		t.Fatalf("idx=%d want 1", got.changeBlockIdx)
	}
	if got.changeCounterText() != "changes: 2/2" {
		t.Fatalf("counter=%q", got.changeCounterText())
	}
}

func TestJumpNextBlockInsideNewFileMoved(t *testing.T) {
	model := New("/tmp")
	model.focus = focusDiff
	model.files = []source.FileInfo{{Path: "new.go", Status: source.StatusAdd}}
	model.fileIdx = 0
	model.height = 40
	model.diffRows = []diff.Row{
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "a"}}},
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "moved"}}, MovedRight: true},
		{Right: []diff.Segment{{Kind: diff.KindAdded, Text: "b"}}},
	}
	model.changeBlockIdx = 0
	next, _ := model.jumpNextBlock()
	got := next.(Model)
	if got.fileIdx != 0 {
		t.Fatalf("fileIdx=%d want stay on new file", got.fileIdx)
	}
	if got.changeBlockIdx != 1 {
		t.Fatalf("idx=%d want 1 (moved block)", got.changeBlockIdx)
	}
	if got.changeCounterText() != "changes: 2/3" {
		t.Fatalf("counter=%q", got.changeCounterText())
	}
}

func baseJumpModel(fileIdx int) Model {
	model := New("/tmp")
	model.focus = focusSources
	model.files = fileListTwo()
	model.fileIdx = fileIdx
	model.diffRows = []diff.Row{
		{
			Left:  []diff.Segment{{Kind: diff.KindUnchanged, Text: "a"}},
			Right: []diff.Segment{{Kind: diff.KindUnchanged, Text: "a"}},
		},
	}
	return model
}

func fileListTwo() []source.FileInfo {
	return []source.FileInfo{
		{Path: pathA, Status: source.StatusModify},
		{Path: pathB, Status: source.StatusModify},
	}
}

func jumpRowPair(
	leftKind diff.SegmentKind,
	leftText string,
	rightKind diff.SegmentKind,
	rightText string,
) diff.Row {
	return diff.Row{
		Left:  []diff.Segment{{Kind: leftKind, Text: leftText}},
		Right: []diff.Segment{{Kind: rightKind, Text: rightText}},
	}
}
