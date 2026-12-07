package diff

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestStartingLineNumbersSkipsCollapse(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: rowBoth("a")},
		{Kind: displayKindRow, Row: rowBoth("b")},
		{Kind: displayKindRow, Row: rowBoth("c")},
		{Kind: displayKindCollapse, HiddenCount: 2},
		{Kind: displayKindRow, Row: rowBoth("d")},
	}
	oldLine, newLine := StartingLineNumbers(display, 4)
	if oldLine != 6 || newLine != 6 {
		t.Fatalf("start=%d/%d want 6/6", oldLine, newLine)
	}
}

func TestFormatDisplayUsesAbsoluteLineNumbers(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: rowBoth("a")},
		{Kind: displayKindRow, Row: rowBoth("b")},
		{Kind: displayKindCollapse, HiddenCount: 2},
		{Kind: displayKindRow, Row: rowBoth("c")},
	}
	oldLine, newLine := StartingLineNumbers(display, 3)
	out := FormatDisplay(display[3:], 80, oldLine, newLine, "", source.StatusModify, 3, -1, -1, "", -1, 0, 0)
	first := strings.Split(out, "\n")[0]
	if !strings.Contains(first, "5") {
		t.Fatalf("expected line 5 in %q", first)
	}
	if strings.Contains(first, "   1 ") {
		t.Fatalf("restarted at 1: %q", first)
	}
}

func TestStampedLineNumbersPreferFileLines(t *testing.T) {
	row := Row{
		Left:      []Segment{{Kind: KindRemoved, Text: "let"}},
		Right:     []Segment{{Kind: KindAdded, Text: "const response"}},
		LeftLine:  267,
		RightLine: 218,
	}
	nums := advanceLineNumbers(row, 1, 1)
	if nums.oldNum != "267" || nums.newNum != "218" {
		t.Fatalf("nums=%q/%q", nums.oldNum, nums.newNum)
	}
	display := []DisplayRow{{Kind: displayKindRow, Row: row}}
	if DisplayIndexForNewLine(display, 218) != 0 {
		t.Fatal("goto stamped 218")
	}
	oldLine, newLine := StartingLineNumbers(display, 0)
	if oldLine != 267 || newLine != 218 {
		t.Fatalf("start=%d/%d", oldLine, newLine)
	}
}

func rowBoth(text string) Row {
	return Row{
		Left:  []Segment{{Kind: KindUnchanged, Text: text}},
		Right: []Segment{{Kind: KindUnchanged, Text: text}},
	}
}
