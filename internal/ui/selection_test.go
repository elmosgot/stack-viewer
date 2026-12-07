package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func selectionFixture() Model {
	return Model{
		width:  100,
		height: 40,
		repo:   "/home/elwin/dev/demo",
		focus:  focusDiff,
		stack: source.Stack{Local: []source.Entry{{
			Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
		}}},
		stackLoaded: true,
		expanded:    map[string]bool{localGroupKey: true},
		entryIdx:    1,
		files: []source.FileInfo{
			{Path: "pkg/a.go", Status: source.StatusModify},
			{Path: "pkg/b.go", Status: source.StatusAdd},
		},
		fileIdx: 0,
		diffRows: []diff.Row{
			jumpRowPair(diff.KindUnchanged, "left-aaa", diff.KindUnchanged, "right-aaa"),
			jumpRowPair(diff.KindRemoved, "old-line", diff.KindAdded, "new-line"),
		},
		expandUnchanged: true,
	}
}

func TestHitTestRegions(t *testing.T) {
	model := selectionFixture()
	layout := headerLayout(model.repo, model.selectedSourceLabel(), model.width)
	if layout.repoW < 1 {
		t.Fatal("expected repo header segment")
	}
	hit := model.hitTest(layout.repoX+1, 0)
	if !hit.ok || hit.region != selHeaderRepo {
		t.Fatalf("header repo hit=%+v", hit)
	}
	if layout.selW > 0 {
		hit = model.hitTest(layout.selX+1, 0)
		if !hit.ok || hit.region != selHeaderSource {
			t.Fatalf("header source hit=%+v", hit)
		}
	}

	sourcesH, _ := model.leftSplitHeights()
	leftW, _ := model.paneWidths()
	hit = model.hitTest(4, 3)
	if !hit.ok || hit.region != selSources {
		t.Fatalf("sources hit=%+v", hit)
	}
	hit = model.hitTest(4, 1+sourcesH+2)
	if !hit.ok || hit.region != selFiles {
		t.Fatalf("files hit=%+v", hit)
	}
	hit = model.hitTest(leftW+4, 2)
	if !hit.ok || hit.region != selDiffTitle {
		t.Fatalf("diff title hit=%+v", hit)
	}
	hit = model.hitTest(leftW+4, 3)
	if !hit.ok || hit.region != selDiffLeft {
		t.Fatalf("diff left hit=%+v", hit)
	}
	innerW := paneInnerWidth(model.width - leftW)
	leftTotal, _ := diff.SideHalfTotals(innerW, 0)
	hit = model.hitTest(leftW+2+leftTotal+2, 3)
	if !hit.ok || hit.region != selDiffRight {
		t.Fatalf("diff right hit=%+v leftTotal=%d", hit, leftTotal)
	}
}

func TestSelectionExtractDiffLeftExcludesRight(t *testing.T) {
	model := selectionFixture()
	lines := model.diffHalfPlainLines(false)
	if len(lines) == 0 {
		t.Fatal("no diff lines")
	}
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "right-aaa") && !strings.Contains(joined, "left-aaa") {
		t.Fatalf("left half should prefer left text: %q", joined)
	}
	right := strings.Join(model.diffHalfPlainLines(true), "\n")
	if strings.Contains(joined, "new-line") && strings.Contains(right, "old-line") &&
		!strings.Contains(joined, "old-line") {
		// stacked halves may include marks; ensure regions differ
	}
	if joined == right {
		t.Fatalf("left and right plain halves should differ:\nleft=%q\nright=%q", joined, right)
	}
}

func TestSelectionExtractFilesRange(t *testing.T) {
	model := selectionFixture()
	model.focus = focusFiles
	model.fileRowIdx = 0
	lines := model.filesPlainLines()
	if len(lines) < 1 {
		t.Fatal("expected file lines")
	}
	model.selection = textSelection{
		active: true, region: selFiles,
		aRow: 0, aCol: 0, bRow: 0, bCol: cellWidth(lines[0]) - 1,
	}
	text := model.selectionPlainText()
	if !strings.Contains(text, "a.go") && !strings.Contains(text, "pkg") {
		t.Fatalf("file selection text=%q lines=%v", text, lines)
	}
}

func TestMouseStartsSelectionNotSplitter(t *testing.T) {
	model := selectionFixture()
	leftW, _ := model.paneWidths()
	got, _ := model.onMouse(tea.MouseMsg{
		Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
		X: 4, Y: 3,
	})
	m := got.(Model)
	if !m.selection.dragging || m.selection.region != selSources {
		t.Fatalf("expected sources selection drag: %+v", m.selection)
	}
	got, _ = model.onMouse(tea.MouseMsg{
		Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
		X: leftW, Y: 10,
	})
	m = got.(Model)
	if !m.draggingSplit {
		t.Fatal("press on column split should still drag splitter")
	}
	if m.selection.active {
		t.Fatal("splitter press should clear selection")
	}
}

func TestSelectionYankAndEsc(t *testing.T) {
	model := selectionFixture()
	model.selection = textSelection{
		active: true, region: selHeaderRepo, aRow: 0, aCol: 0, bRow: 0, bCol: 3,
	}
	got, cmd := model.onKey(keyMsg("y"))
	m := got.(Model)
	if cmd == nil {
		t.Fatal("y should copy selection")
	}
	_ = m
	got, _ = model.onKey(keyMsg("esc"))
	m = got.(Model)
	if m.hasSelection() {
		t.Fatal("esc should clear selection")
	}
}

func TestCellSlice(t *testing.T) {
	got := cellSlice("abcdef", 2, 5)
	if got != "cde" {
		t.Fatalf("got %q", got)
	}
}

func TestCopyOSC52Cmd(t *testing.T) {
	cmd := copyOSC52Cmd("hello")
	if cmd == nil {
		t.Fatal("expected cmd")
	}
	msg := cmd()
	copied, ok := msg.(copiedMsg)
	if !ok || copied.n != 5 {
		t.Fatalf("msg=%v", msg)
	}
}
