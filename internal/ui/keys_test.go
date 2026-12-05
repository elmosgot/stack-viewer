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

func TestListLineSelectedDifferentStyle(t *testing.T) {
	if activeStyle.GetBackground() == selectedStyle.GetBackground() {
		t.Fatal("selected row should use different background")
	}
}
