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

func TestFilesPaneTitleCounter(t *testing.T) {
	model := Model{
		files: []source.FileInfo{
			{Path: "a.go", Status: source.StatusModify},
			{Path: "b.go", Status: source.StatusModify},
			{Path: "c.go", Status: source.StatusModify},
		},
		fileIdx: 1,
	}
	title := model.filesPaneTitle(40)
	if !strings.HasPrefix(title, "Files") {
		t.Fatalf("prefix=%q", title)
	}
	if !strings.HasSuffix(title, "2/3") {
		t.Fatalf("counter=%q", title)
	}
	if lipgloss.Width(title) != 40 {
		t.Fatalf("width=%d want 40", lipgloss.Width(title))
	}
	empty := Model{}.filesPaneTitle(20)
	if !strings.HasSuffix(empty, "0/0") {
		t.Fatalf("empty counter=%q", empty)
	}
}

func TestFilesPaneTitleCounterUsesDisplayOrder(t *testing.T) {
	// Git index 0 is zzz.go but display order puts a/one.go first.
	model := Model{
		files: []source.FileInfo{
			{Path: "zzz.go", Status: source.StatusModify},
			{Path: "a/one.go", Status: source.StatusModify},
			{Path: "b/x.go", Status: source.StatusModify},
		},
		fileIdx: 1, // a/one.go → display position 1
	}
	title := model.filesPaneTitle(40)
	if !strings.HasSuffix(title, "1/3") {
		t.Fatalf("counter=%q want 1/3 for first display file", title)
	}
	model.fileIdx = 0 // zzz.go → last in display order
	title = model.filesPaneTitle(40)
	if !strings.HasSuffix(title, "3/3") {
		t.Fatalf("counter=%q want 3/3 for last display file", title)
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

func TestFormatAppHeaderIncludesSelection(t *testing.T) {
	header := formatAppHeader("/home/elwin/dev/repo", "feature/BADM-4031", 80)
	if !strings.Contains(header, "stack-viewer") {
		t.Fatalf("missing app name: %q", header)
	}
	if !strings.Contains(header, "/home/elwin/dev/repo") {
		t.Fatalf("missing repo: %q", header)
	}
	if !strings.Contains(header, "feature/BADM-4031") {
		t.Fatalf("missing selection: %q", header)
	}
	if lipgloss.Width(header) > 80 {
		t.Fatalf("width=%d want <=80 text=%q", lipgloss.Width(header), header)
	}
}

func TestFormatAppHeaderTruncatesToWidth(t *testing.T) {
	header := formatAppHeader(
		"/home/elwin/dev/very-long-repository-path-name",
		"feature/BADM-3058-BADM-4031-support-put-method",
		40,
	)
	if lipgloss.Width(header) > 40 {
		t.Fatalf("width=%d want <=40 text=%q", lipgloss.Width(header), header)
	}
	if !strings.Contains(header, "stack-viewer") {
		t.Fatalf("missing app name: %q", header)
	}
}

func TestSelectedSourceLabelUsesNodeKey(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Local: []source.Entry{
				{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
			},
			Nodes: []*source.StackNode{{Branch: "feature/demo", Parent: "main"}},
		},
		expanded: map[string]bool{
			localGroupKey:                       true,
			branchesGroupKey:                    true,
			pathGroupKey("branches", "feature"): true,
		},
		commitSelections: map[string]source.Entry{},
		entryIdx:         1,
	}
	rows := model.sourceRows()
	for i, row := range rows {
		if row.nodeKey == "feature/demo" {
			model.entryIdx = i
			break
		}
	}
	if got := model.selectedSourceLabel(); got != "feature/demo" {
		t.Fatalf("label=%q rows=%v", got, labels(rows))
	}
}
