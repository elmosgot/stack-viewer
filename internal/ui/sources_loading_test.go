package ui

import (
	"strings"
	"testing"
	"unicode"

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
	if !strings.Contains(pane, "loading…") {
		t.Fatalf("sources pane=%q want loading…", pane)
	}
	if strings.Contains(pane, "(no sources)") {
		t.Fatal("should not show empty state while loading")
	}
}

func TestLoadingLabelUsesBrailleSpinner(t *testing.T) {
	model := New("/tmp/repo")
	label := model.loadingLabel()
	if !strings.HasSuffix(label, "loading…") {
		t.Fatalf("label=%q", label)
	}
	prefix := strings.TrimSuffix(label, "loading…")
	hasBraille := false
	for _, r := range prefix {
		if unicode.In(r, unicode.Braille) {
			hasBraille = true
			break
		}
	}
	if !hasBraille {
		t.Fatalf("expected braille spinner in %q", label)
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
	if strings.Contains(pane, "loading…") {
		t.Fatalf("after load: %q", pane)
	}
	if !strings.Contains(pane, "Working tree") {
		t.Fatalf("after load missing sources: %q", pane)
	}
}
