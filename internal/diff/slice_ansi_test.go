package diff

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestSliceANSISkipsColumns(t *testing.T) {
	styled := lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("abcdefghij")
	got := sliceANSI(styled, 4, 3)
	plain := stripANSI(got)
	if plain != "efg" {
		t.Fatalf("slice=%q want efg", plain)
	}
	if lipgloss.Width(got) != 3 {
		t.Fatalf("width=%d", lipgloss.Width(got))
	}
}

func TestFormatDisplayColOffsetShowsLaterChars(t *testing.T) {
	long := strings.Repeat("x", 20) + "TAIL"
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: long}},
			Right: []Segment{{Kind: KindUnchanged, Text: long}},
		},
	}}
	clipped := stripANSI(FormatDisplay(display, 40, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 0, 0))
	scrolled := stripANSI(FormatDisplay(display, 40, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 20, 0))
	if strings.Contains(clipped, "TAIL") {
		t.Fatalf("expected clip without offset: %q", clipped)
	}
	if !strings.Contains(scrolled, "TAIL") {
		t.Fatalf("expected TAIL with offset: %q", scrolled)
	}
}

func TestMaxCodeColOffset(t *testing.T) {
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: "short"}},
			Right: []Segment{{Kind: KindUnchanged, Text: strings.Repeat("a", 30)}},
		},
	}}
	if got := MaxCodeColOffset(display, 10); got != 20 {
		t.Fatalf("max=%d want 20", got)
	}
	if got := MaxCodeColOffset(display, 40); got != 0 {
		t.Fatalf("max=%d want 0", got)
	}
}
