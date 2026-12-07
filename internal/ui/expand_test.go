package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func expandFixture() Model {
	rows := make([]diff.Row, 0, 10)
	for i := 0; i < 8; i++ {
		rows = append(rows, jumpRowPair(diff.KindUnchanged, "x", diff.KindUnchanged, "x"))
	}
	rows = append(rows, jumpRowPair(diff.KindRemoved, "old", diff.KindAdded, "new"))
	return Model{
		width: 100, height: 40, focus: focusDiff,
		files:          []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		fileIdx:        0,
		diffRows:       rows,
		changeBlockIdx: 0,
	}
}

func TestExpandKeyTogglesUnchanged(t *testing.T) {
	model := expandFixture()
	collapsed := model.diffDisplay()
	if len(collapsed) >= len(model.diffRows) {
		t.Fatalf("expected collapse: display=%d rows=%d", len(collapsed), len(model.diffRows))
	}
	got, _ := model.onExpandKey()
	m := got.(Model)
	if !m.expandUnchanged {
		t.Fatal("expected expandUnchanged")
	}
	expanded := m.diffDisplay()
	if len(expanded) != len(m.diffRows) {
		t.Fatalf("expanded=%d want %d", len(expanded), len(m.diffRows))
	}
	for _, item := range expanded {
		if item.Kind == "collapse" {
			t.Fatal("collapse marker while expanded")
		}
	}
	got, _ = m.onExpandKey()
	m = got.(Model)
	if m.expandUnchanged {
		t.Fatal("expected collapsed again")
	}
	if len(m.diffDisplay()) != len(collapsed) {
		t.Fatalf("re-collapse len=%d want %d", len(m.diffDisplay()), len(collapsed))
	}
}

func TestExpandClearsOnFileSwitch(t *testing.T) {
	model := expandFixture()
	model.expandUnchanged = true
	model.files = []source.FileInfo{
		{Path: "a.go", Status: source.StatusModify},
		{Path: "b.go", Status: source.StatusModify},
	}
	model.stack = source.Stack{Local: []source.Entry{{
		Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
	}}}
	model.entryIdx = 1
	got, _ := model.moveFile(1)
	m := got.(Model)
	if m.expandUnchanged {
		t.Fatal("file switch should clear expand")
	}
}
