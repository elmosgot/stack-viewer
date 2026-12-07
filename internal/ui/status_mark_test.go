package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestStatusMarkLetters(t *testing.T) {
	if statusMark(source.StatusAdd) != "A" {
		t.Fatal("add")
	}
	if statusMark(source.StatusUntracked) != "?" {
		t.Fatal("untracked")
	}
	if statusMark(source.StatusModify) != "M" {
		t.Fatal("modify")
	}
	if statusMark(source.StatusDelete) != "D" {
		t.Fatal("delete")
	}
	if statusMark(source.StatusConflict) != "U" {
		t.Fatal("conflict")
	}
}

func TestFileListLineKeepsStatusColorWhenFocused(t *testing.T) {
	cases := []struct {
		status source.Status
		mark   string
		color  lipgloss.Color
	}{
		{source.StatusAdd, "A", badgeGreen},
		{source.StatusUntracked, "?", badgeGreen},
		{source.StatusModify, "M", badgeYellow},
		{source.StatusDelete, "D", badgeRed},
		{source.StatusConflict, "U", badgeOrange},
	}
	for _, tc := range cases {
		line := fileListLine(rowFocused, tc.mark, "path.go", statusMarkColor(tc.status), 40)
		colored := lipgloss.NewStyle().
			Foreground(tc.color).
			Background(rowBackground(rowFocused)).
			Render(tc.mark)
		if !strings.Contains(line, colored) {
			t.Fatalf("status %s missing colored mark in %q (want fragment %q)",
				tc.mark, line, colored)
		}
		if !strings.Contains(line, "path.go") {
			t.Fatalf("missing path in %q", line)
		}
	}
}

func TestFileListLineSingleSpaceAfterMark(t *testing.T) {
	bg := rowBackground(rowNormal)
	line := fileListLine(rowNormal, "M", "path.go", badgeYellow, 40)
	single := styleBadge("M", badgeYellow, bg) + styleBadge(" ", badgeMuted, bg) + "path.go"
	double := styleBadge("M", badgeYellow, bg) + styleBadge("  ", badgeMuted, bg) + "path.go"
	if !strings.Contains(line, single) {
		t.Fatalf("want single space after mark in %q", line)
	}
	if strings.Contains(line, double) {
		t.Fatalf("unexpected double space after mark in %q", line)
	}
}
