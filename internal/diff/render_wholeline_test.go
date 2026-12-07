package diff

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/elmosgot/stack-viewer/internal/source"
	"github.com/muesli/termenv"
)

func TestFormatDisplayWholeLineUsesChroma(t *testing.T) {
	forceColorProfile(t)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindRemoved, Text: "oldFn()"}},
			Right:     []Segment{{Kind: KindAdded, Text: "newFn()"}},
			LeftLine:  1,
			RightLine: 1,
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "main.go", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	if strings.Contains(out, removedStyle.Render("oldFn()")) {
		t.Fatalf("whole removed line should not use remove background: %q", out)
	}
	if strings.Contains(out, addedStyle.Render("newFn()")) {
		t.Fatalf("whole added line should not use add background: %q", out)
	}
	if !strings.Contains(out, removedGutterStyle.Render(" − ")) {
		t.Fatalf("missing colored remove gutter: %q", out)
	}
	if !strings.Contains(out, addedGutterStyle.Render(" + ")) {
		t.Fatalf("missing colored add gutter: %q", out)
	}
	wantLeft := highlightPlain("oldFn()", "go")
	wantRight := highlightPlain("newFn()", "go")
	if !strings.Contains(out, wantLeft) || !strings.Contains(out, wantRight) {
		t.Fatalf("expected chroma code, out=%q left=%q right=%q", out, wantLeft, wantRight)
	}
}

func TestFormatDisplayWordDiffKeepsBackgrounds(t *testing.T) {
	forceColorProfile(t)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindRemoved, Text: "old"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindAdded, Text: "new"},
			},
			LeftLine:  1,
			RightLine: 1,
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "file.ts", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	if !strings.Contains(out, removedStyle.Render("old")) {
		t.Fatalf("word-diff should keep remove background: %q", out)
	}
	if !strings.Contains(out, addedStyle.Render("new")) {
		t.Fatalf("word-diff should keep add background: %q", out)
	}
}

func TestFormatDisplayIndentOnlyUnchangedIsWholeLine(t *testing.T) {
	forceColorProfile(t)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "\t"},
				{Kind: KindRemoved, Text: "gone"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "\t"},
				{Kind: KindAdded, Text: "here"},
			},
			LeftLine:  1,
			RightLine: 1,
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "main.go", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	if strings.Contains(out, removedStyle.Render("gone")) {
		t.Fatalf("indent-only side should use chroma, not remove background: %q", out)
	}
	if strings.Contains(out, addedStyle.Render("here")) {
		t.Fatalf("indent-only side should use chroma, not add background: %q", out)
	}
	leftText, _ := expandTabs("\tgone", 0)
	rightText, _ := expandTabs("\there", 0)
	if !strings.Contains(out, highlightPlain(leftText, "go")) {
		t.Fatalf("expected chroma for left whole line: %q", out)
	}
	if !strings.Contains(out, highlightPlain(rightText, "go")) {
		t.Fatalf("expected chroma for right whole line: %q", out)
	}
}

func forceColorProfile(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}
