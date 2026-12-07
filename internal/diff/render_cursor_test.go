package diff

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFormatDisplayPaintsCursorOnCurrentBlock(t *testing.T) {
	display := sampleBlocks()
	out := FormatDisplay(display, 80, 1, 1, "", source.StatusModify, 0, 1, 3, "", -1, 0, 0)
	lines := strings.Split(out, "\n")
	if len(lines) < 5 {
		t.Fatalf("lines=%d", len(lines))
	}
	if !strings.HasPrefix(stripAnsi(lines[0]), " ") {
		t.Fatalf("row0 cursor=%q", lines[0])
	}
	if !strings.HasPrefix(stripAnsi(lines[1]), ">") {
		t.Fatalf("row1 cursor=%q", lines[1])
	}
	if !strings.HasPrefix(stripAnsi(lines[2]), ">") {
		t.Fatalf("row2 cursor=%q", lines[2])
	}
	if !strings.HasPrefix(stripAnsi(lines[3]), " ") {
		t.Fatalf("row3 cursor=%q", lines[3])
	}
}

func stripAnsi(text string) string {
	var out strings.Builder
	inEsc := false
	for _, r := range text {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
