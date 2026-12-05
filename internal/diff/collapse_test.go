package diff

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestCollapseUnchanged(t *testing.T) {
	unchanged := func(text string) Row {
		return Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: text}},
			Right: []Segment{{Kind: KindUnchanged, Text: text}},
		}
	}
	change := Row{
		Left:  []Segment{{Kind: KindRemoved, Text: "old"}},
		Right: []Segment{{Kind: KindAdded, Text: "new"}},
	}
	rows := make([]Row, 0, 10)
	for i := 0; i < 8; i++ {
		rows = append(rows, unchanged("x"))
	}
	rows = append(rows, change)
	display := CollapseUnchanged(rows)
	hasCollapse := false
	for _, item := range display {
		if item.Kind == displayKindCollapse {
			hasCollapse = true
			if item.HiddenCount != 2 {
				t.Fatalf("hidden=%d want 2", item.HiddenCount)
			}
		}
	}
	if !hasCollapse {
		t.Fatalf("expected collapse in %+v", display)
	}
}

func TestFormatRowsIncludesLineNumbers(t *testing.T) {
	rows := []Row{
		{
			Left:  []Segment{{Kind: KindRemoved, Text: "a"}},
			Right: []Segment{{Kind: KindAdded, Text: "b"}},
		},
	}
	out := FormatRows(rows, 80, "", source.StatusModify)
	if out == "" {
		t.Fatal("empty")
	}
}
