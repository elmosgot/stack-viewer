package diff

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestExpandTabs(t *testing.T) {
	text, col := expandTabs("\t\tfoo", 0)
	if text != "        foo" || col != 11 {
		t.Fatalf("got %q col=%d", text, col)
	}
	text, col = expandTabs("ab\tc", 0)
	if text != "ab  c" || col != 5 {
		t.Fatalf("got %q col=%d", text, col)
	}
	text, col = expandTabs("\t", 2)
	if text != "  " || col != 4 {
		t.Fatalf("carry got %q col=%d", text, col)
	}
}

func TestFormatDisplayKeepsRightColumnAlignedWithTabs(t *testing.T) {
	out := FormatDisplay(tabDisplayRows(), 40, 7, 70, "", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	lines := strings.Split(out, "\n")
	if len(lines) != 2 {
		t.Fatalf("lines=%d want 2", len(lines))
	}
	clean0 := stripANSI(lines[0])
	clean1 := stripANSI(lines[1])
	for _, line := range lines {
		clean := stripANSI(line)
		if strings.ContainsRune(clean, '\t') {
			t.Fatalf("unexpanded tab in %q", clean)
		}
	}
	if lipgloss.Width(clean0) != lipgloss.Width(clean1) {
		t.Fatalf("line widths differ: %d vs %d", lipgloss.Width(clean0), lipgloss.Width(clean1))
	}
}

func tabDisplayRows() []DisplayRow {
	return []DisplayRow{
		{
			Kind: displayKindRow,
			Row: Row{
				Left:  []Segment{{Kind: KindUnchanged, Text: "\t\tfoo"}},
				Right: []Segment{{Kind: KindUnchanged, Text: "bar"}},
			},
		},
		{
			Kind: displayKindRow,
			Row: Row{
				Left:  []Segment{{Kind: KindRemoved, Text: "\tbar"}},
				Right: []Segment{{Kind: KindAdded, Text: "baz"}},
			},
		},
	}
}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(text string) string {
	return ansiRE.ReplaceAllString(text, "")
}
