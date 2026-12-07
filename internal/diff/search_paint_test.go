package diff

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestPaintSideHighlightsSearchHit(t *testing.T) {
	forceSearchColor(t)
	segments := []Segment{{Kind: KindUnchanged, Text: "hello World"}}
	got := paintSide(segments, "", paintModeDiff, "world", false)
	want := searchHitStyle.Render("World")
	if !strings.Contains(got, want) {
		t.Fatalf("missing search hit style: %q", got)
	}
	if strings.Contains(got, removedStyle.Render("World")) {
		t.Fatalf("should not use remove style: %q", got)
	}
}

func TestPaintSideSearchCaseInsensitive(t *testing.T) {
	forceSearchColor(t)
	segments := []Segment{{Kind: KindAdded, Text: "FooBar"}}
	got := paintSide(segments, "", paintModeDiff, "foo", false)
	if !strings.Contains(got, searchHitStyle.Render("Foo")) {
		t.Fatalf("expected case-insensitive hit: %q", got)
	}
}

func TestPaintSideEmptyQueryUnchanged(t *testing.T) {
	forceSearchColor(t)
	segments := []Segment{
		{Kind: KindUnchanged, Text: "const "},
		{Kind: KindAdded, Text: "x"},
	}
	got := paintSide(segments, "typescript", paintModeDiff, "", false)
	if !strings.Contains(got, addedStyle.Render("x")) {
		t.Fatalf("empty query should keep add style: %q", got)
	}
}

func TestFormatDisplayAppliesSearchQuery(t *testing.T) {
	forceSearchColor(t)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: "alpha"}},
			Right: []Segment{{Kind: KindUnchanged, Text: "findme here"}},
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "", source.StatusModify, 0, -1, -1, "FINDME", -1, 0, 0)
	if !strings.Contains(out, searchHitStyle.Render("findme")) {
		t.Fatalf("FormatDisplay missing hit: %q", out)
	}
}

func TestFormatDisplayBrightensCurrentMatch(t *testing.T) {
	forceSearchColor(t)
	display := []DisplayRow{
		{
			Kind: displayKindRow,
			Row: Row{
				Left:  []Segment{{Kind: KindUnchanged, Text: "hit one"}},
				Right: []Segment{{Kind: KindUnchanged, Text: "hit one"}},
			},
		},
		{
			Kind: displayKindRow,
			Row: Row{
				Left:  []Segment{{Kind: KindUnchanged, Text: "hit two"}},
				Right: []Segment{{Kind: KindUnchanged, Text: "hit two"}},
			},
		},
	}
	out := FormatDisplay(display, 100, 1, 1, "", source.StatusModify, 0, -1, -1, "hit", 1, 0, 0)
	if !strings.Contains(out, searchHitStyle.Render("hit")) {
		t.Fatalf("missing muted hit: %q", out)
	}
	if !strings.Contains(out, searchCurrentStyle.Render("hit")) {
		t.Fatalf("missing current hit: %q", out)
	}
}

func forceSearchColor(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}
