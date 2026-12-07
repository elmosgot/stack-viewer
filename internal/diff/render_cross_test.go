package diff

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFormatDisplayCrossMixesFiles(t *testing.T) {
	left := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{{Kind: KindRemoved, Text: "from-a"}}, LeftLine: 1,
		}},
	}
	right := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Right: []Segment{{Kind: KindAdded, Text: "into-b"}}, RightLine: 7,
		}},
	}
	out := FormatDisplayCross(
		left, right, 80, 1, 0, 0,
		"a.go", "b.go", source.StatusModify, source.StatusModify,
		-1, -1, -1, -1, true, "", -1, 0, 0,
	)
	plain := stripANSI(out)
	if !strings.Contains(plain, "from-a") || !strings.Contains(plain, "into-b") {
		t.Fatalf("expected both sides: %q", plain)
	}
	if !strings.Contains(plain, "1") || !strings.Contains(plain, "7") {
		t.Fatalf("expected line numbers: %q", plain)
	}
}

func TestFormatDisplayCrossCursorBothSides(t *testing.T) {
	left := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{{Kind: KindRemoved, Text: "L0"}}, LeftLine: 1,
		}},
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{{Kind: KindRemoved, Text: "L1"}}, LeftLine: 2,
		}},
	}
	right := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Right: []Segment{{Kind: KindAdded, Text: "R0"}}, RightLine: 1,
		}},
		{Kind: displayKindRow, Row: Row{
			Right: []Segment{{Kind: KindAdded, Text: "R1"}}, RightLine: 2,
		}},
	}
	out := FormatDisplayCross(
		left, right, 80, 2, 0, 0,
		"a.go", "b.go", source.StatusModify, source.StatusModify,
		1, 2, 0, 1, true, "", -1, 0, 0,
	)
	lines := strings.Split(stripANSI(out), "\n")
	if len(lines) < 2 {
		t.Fatalf("lines=%v", lines)
	}
	if !strings.HasPrefix(strings.TrimLeft(lines[0], " "), ">") && !strings.Contains(lines[0], ">") {
		// right side cursor on first row
		if !strings.Contains(lines[0], ">") {
			t.Fatalf("expected right cursor on row0: %q", lines[0])
		}
	}
	if !strings.Contains(lines[1], ">") {
		t.Fatalf("expected left cursor on row1: %q", lines[1])
	}
}
