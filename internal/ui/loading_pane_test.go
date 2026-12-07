package ui

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestSelectFileShowsLoadingNotOldDiff(t *testing.T) {
	model := New("/tmp")
	model.height = 40
	model.stack = source.Stack{Local: []source.Entry{{
		Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
	}}}
	model.entryIdx = 1
	model.files = fileListTwo()
	model.fileIdx = 0
	model.diffScroll = 50
	model.changeBlockIdx = 2
	model.diffRows = []diff.Row{
		jumpRowPair(diff.KindRemoved, "old-bottom", diff.KindAdded, "old-bottom"),
	}
	model.loading = false

	next, _ := model.selectFile(1)
	got := next.(Model)
	if !got.loading {
		t.Fatal("expected loading")
	}
	if len(got.diffRows) != 0 {
		t.Fatalf("diffRows=%d want cleared", len(got.diffRows))
	}
	if got.diffScroll != 0 {
		t.Fatalf("diffScroll=%d want 0", got.diffScroll)
	}
	lines := got.diffPaneLines(80, 10)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "loading…") {
		t.Fatalf("pane=%q want loading…", joined)
	}
	if strings.Contains(joined, "old-bottom") {
		t.Fatalf("pane still shows old content: %q", joined)
	}
}
