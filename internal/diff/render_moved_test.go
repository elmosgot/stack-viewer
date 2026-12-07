package diff

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/elmosgot/stack-viewer/internal/source"
	"github.com/muesli/termenv"
)

func TestFormatDisplayMovedGutters(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindRemoved, Text: "oldFn()"}},
			Right:     []Segment{{Kind: KindAdded, Text: "newFn()"}},
			LeftLine:  1,
			RightLine: 1,
			MovedLeft: true, MovedRight: true,
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "main.go", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	leftMark := movedGutterStyle.Render(" « ")
	rightMark := movedGutterStyle.Render(" » ")
	if !strings.Contains(out, leftMark) {
		t.Fatalf("missing moved-left gutter: %q", out)
	}
	if !strings.Contains(out, rightMark) {
		t.Fatalf("missing moved-right gutter: %q", out)
	}
	if strings.Contains(out, removedGutterStyle.Render(" − ")) {
		t.Fatalf("should not use remove gutter: %q", out)
	}
	if strings.Contains(out, addedGutterStyle.Render(" + ")) {
		t.Fatalf("should not use add gutter: %q", out)
	}
}
