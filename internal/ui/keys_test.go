package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestClampIndex(t *testing.T) {
	if clampIndex(-1, 3) != 0 {
		t.Fatal("low")
	}
	if clampIndex(9, 3) != 2 {
		t.Fatal("high")
	}
	if clampIndex(1, 0) != 0 {
		t.Fatal("empty")
	}
}

func TestNextFocus(t *testing.T) {
	if nextFocus(focusSources) != focusFiles {
		t.Fatal("sources->files")
	}
	if nextFocus(focusFiles) != focusDiff {
		t.Fatal("files->diff")
	}
	if nextFocus(focusDiff) != focusSources {
		t.Fatal("diff->sources")
	}
}

func TestPrevFocus(t *testing.T) {
	if prevFocus(focusSources) != focusDiff {
		t.Fatal("sources->diff")
	}
	if prevFocus(focusDiff) != focusFiles {
		t.Fatal("diff->files")
	}
	if prevFocus(focusFiles) != focusSources {
		t.Fatal("files->sources")
	}
}

func TestStatusMark(t *testing.T) {
	if statusMark("add") != "A" {
		t.Fatal("add")
	}
	if statusMark("delete") != "D" {
		t.Fatal("delete")
	}
	if statusMark("modify") != "M" {
		t.Fatal("modify")
	}
}

func TestListLineSingleRow(t *testing.T) {
	line := listLine(rowFocused, "very-long-branch-name-that-would-wrap-in-a-narrow-pane", 20)
	if lipgloss.Width(line) > 20 {
		t.Fatalf("wrapped or too wide: width=%d text=%q", lipgloss.Width(line), line)
	}
}

func TestResizeKeysOnlyOnLeftFocus(t *testing.T) {
	model := Model{width: 100, height: 24, focus: focusSources}
	cur, _ := model.paneWidths()
	got, _ := model.onKey(keyMsg("+"))
	m := got.(Model)
	leftW, _ := m.paneWidths()
	if leftW != cur+leftResizeStep {
		t.Fatalf("sources +: left=%d want %d", leftW, cur+leftResizeStep)
	}
	m.focus = focusFiles
	cur, _ = m.paneWidths()
	got, _ = m.onKey(keyMsg("-"))
	m = got.(Model)
	leftW, _ = m.paneWidths()
	if leftW != cur-leftResizeStep {
		t.Fatalf("files -: left=%d want %d", leftW, cur-leftResizeStep)
	}
	before := m.leftWidth
	m.focus = focusDiff
	got, _ = m.onKey(keyMsg("+"))
	m = got.(Model)
	if m.leftWidth != before {
		t.Fatalf("diff focus should not resize: %d -> %d", before, m.leftWidth)
	}
}

func TestListLineSelectedDifferentStyle(t *testing.T) {
	if activeStyle.GetBackground() == selectedStyle.GetBackground() {
		t.Fatal("selected row should use different background")
	}
}
