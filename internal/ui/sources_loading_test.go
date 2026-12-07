package ui

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestNewStartsLoadingSources(t *testing.T) {
	model := New("/tmp/repo")
	if !model.loading {
		t.Fatal("expected loading on open")
	}
	if model.stackLoaded {
		t.Fatal("stack should not be loaded yet")
	}
	model.width, model.height = 80, 24
	sourcesH, _ := model.leftSplitHeights()
	leftW, _ := model.paneWidths()
	pane := model.renderSources(leftW, sourcesH)
	if !strings.Contains(pane, "Loading") {
		t.Fatalf("sources pane=%q want Loading", pane)
	}
	if strings.Contains(pane, "(no sources)") {
		t.Fatal("should not show empty state while loading")
	}
}

func TestLoadingLabelAnimatesDots(t *testing.T) {
	model := New("/tmp/repo")
	want := []string{"Loading", "Loading.", "Loading..", "Loading..."}
	for i, label := range want {
		model.loadingFrame = i
		if got := model.loadingLabel(); got != label {
			t.Fatalf("frame %d: got %q want %q", i, got, label)
		}
	}
	model.loadingFrame = 0
	next, cmd := model.Update(loadingTickMsg{})
	got := next.(Model)
	if cmd == nil {
		t.Fatal("expected tick to reschedule")
	}
	if got.loadingFrame != 1 {
		t.Fatalf("frame=%d want 1", got.loadingFrame)
	}
}

func TestOnStackMarksLoaded(t *testing.T) {
	model := New("/tmp/repo")
	model.width, model.height = 80, 24
	next, _ := model.onStack(stackMsg{stack: source.Stack{
		Local: []source.Entry{{
			Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
		}},
	}})
	got := next.(Model)
	if !got.stackLoaded {
		t.Fatal("expected stackLoaded")
	}
	sourcesH, _ := got.leftSplitHeights()
	leftW, _ := got.paneWidths()
	pane := got.renderSources(leftW, sourcesH)
	if strings.Contains(pane, "Loading") {
		t.Fatalf("after load: %q", pane)
	}
	if !strings.Contains(pane, "Working tree") {
		t.Fatalf("after load missing sources: %q", pane)
	}
}
