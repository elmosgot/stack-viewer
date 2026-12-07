package diff

import (
	"strings"
	"testing"
)

func TestExpandUnifiedUnchangedAndChange(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: "keep"}},
			Right: []Segment{{Kind: KindUnchanged, Text: "keep"}},
		}},
		{Kind: displayKindRow, Row: Row{
			Left:  []Segment{{Kind: KindRemoved, Text: "old"}},
			Right: []Segment{{Kind: KindAdded, Text: "new"}},
		}},
		{Kind: displayKindCollapse, HiddenCount: 4},
	}
	got := ExpandUnified(display)
	if len(got) != 4 {
		t.Fatalf("len=%d want 4", len(got))
	}
	if got[0].Unified != UnifiedContext {
		t.Fatalf("context kind=%d", got[0].Unified)
	}
	if got[1].Unified != UnifiedRemoved || got[2].Unified != UnifiedAdded {
		t.Fatalf("change kinds=%d,%d", got[1].Unified, got[2].Unified)
	}
	if got[3].Kind != displayKindCollapse || got[3].HiddenCount != 4 {
		t.Fatalf("collapse=%+v", got[3])
	}
}

func TestFormatDisplayUnifiedPaintsStacked(t *testing.T) {
	display := ExpandUnified([]DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindRemoved, Text: "old"}},
			Right: []Segment{{Kind: KindAdded, Text: "new"}},
		},
	}})
	out := FormatDisplayUnified(display, 80, 1, 1, "a.go", 0, -1, -1, "", -1, 0)
	plain := stripANSI(out)
	if plain == "" {
		t.Fatal("empty")
	}
	if !strings.Contains(plain, "old") || !strings.Contains(plain, "new") {
		t.Fatalf("out=%q", plain)
	}
}
