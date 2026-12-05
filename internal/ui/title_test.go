package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFormatDiffTitleRightAlignsCounter(t *testing.T) {
	title := formatDiffTitle("Diff · ", "hooks.ts", "changes: 2/5", 40)
	if !strings.HasPrefix(title, "Diff · hooks.ts") {
		t.Fatalf("prefix=%q", title)
	}
	if !strings.HasSuffix(title, "changes: 2/5") {
		t.Fatalf("suffix=%q", title)
	}
	if lipgloss.Width(title) != 40 {
		t.Fatalf("width=%d want 40", lipgloss.Width(title))
	}
}

func TestDiffPaneTitleShowsOffsetMarker(t *testing.T) {
	model := Model{
		files: []source.FileInfo{{Path: "a.go"}}, fileIdx: 0, rightOffset: 12,
	}
	title := model.diffPaneTitle(60)
	if !strings.Contains(title, "offset +12") {
		t.Fatalf("missing offset marker: %q", title)
	}
}
