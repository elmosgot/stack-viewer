package diff

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFormatDisplayFuzzyGutter(t *testing.T) {
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindRemoved, Text: "old"}},
			Right:     []Segment{{Kind: KindAdded, Text: "new"}},
			MovedLeft: true, MovedRight: true,
			FuzzyLeft: true, FuzzyRight: true,
		},
	}}
	out := FormatDisplay(display, 80, 1, 1, "a.php", source.StatusModify, 0, -1, -1, "", -1, 0, 0)
	plain := stripANSI(out)
	if !strings.Contains(plain, "~") {
		t.Fatalf("expected fuzzy gutter: %q", plain)
	}
}
