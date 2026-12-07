package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestForceOpenKeyReloadsWhenStubbed(t *testing.T) {
	model := New("/tmp")
	model.focus = focusDiff
	model.diffStub = "oversize · o open anyway"
	model.height = 20
	model.width = 80
	model.stack = source.Stack{Local: []source.Entry{
		{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
	}}
	model.entryIdx = 1
	model.files = []source.FileInfo{
		{Path: "big.json", Status: source.StatusModify},
	}
	model.fileIdx = 0
	next, cmd := model.onForceOpenKey()
	got := next.(Model)
	if !got.forceOpen {
		t.Fatal("expected forceOpen")
	}
	if cmd == nil {
		t.Fatal("expected reload cmd")
	}
}

func TestForceOpenIgnoredWithoutStub(t *testing.T) {
	model := New("/tmp")
	model.focus = focusDiff
	model.diffStub = ""
	next, cmd := model.onForceOpenKey()
	got := next.(Model)
	if got.forceOpen || cmd != nil {
		t.Fatal("should ignore without stub")
	}
}
