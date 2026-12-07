package diff

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFormatDisplaySplitMatchesAligned(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: rowBoth("alpha")},
		{Kind: displayKindRow, Row: rowBoth("beta")},
		{Kind: displayKindRow, Row: rowBoth("gamma")},
	}
	aligned := FormatDisplay(display, 80, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	split := FormatDisplaySplit(display, 80, 3, 0, 0, "", source.StatusModify, -1, -1, "", -1, 0, 0)
	if stripANSI(aligned) != stripANSI(split) {
		t.Fatalf("aligned=%q\nsplit=%q", stripANSI(aligned), stripANSI(split))
	}
}

func TestFormatDisplaySplitUsesIndependentRows(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: rowBoth("left0")},
		{Kind: displayKindRow, Row: rowBoth("left1")},
		{Kind: displayKindRow, Row: rowBoth("right2")},
	}
	out := FormatDisplaySplit(display, 80, 1, 0, 2, "", source.StatusModify, -1, -1, "", -1, 0, 0)
	plain := stripANSI(out)
	if !strings.Contains(plain, "left0") || !strings.Contains(plain, "right2") {
		t.Fatalf("expected mixed rows: %q", plain)
	}
	if strings.Contains(plain, "left1") {
		t.Fatalf("unexpected middle row: %q", plain)
	}
	if !strings.Contains(plain, "1") || !strings.Contains(plain, "3") {
		t.Fatalf("expected line numbers 1 and 3: %q", plain)
	}
}

func TestFormatDisplaySplitCollapseHalf(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: rowBoth("keep")},
		{Kind: displayKindCollapse, HiddenCount: 4},
		{Kind: displayKindRow, Row: rowBoth("after")},
	}
	out := FormatDisplaySplit(display, 80, 1, 1, 0, "", source.StatusModify, -1, -1, "", -1, 0, 0)
	plain := stripANSI(out)
	if !strings.Contains(plain, "⋯ 4 unchanged") {
		t.Fatalf("missing collapse half: %q", plain)
	}
	if !strings.Contains(plain, "keep") {
		t.Fatalf("missing right-side keep: %q", plain)
	}
}
