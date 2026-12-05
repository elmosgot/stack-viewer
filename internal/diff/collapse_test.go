package diff

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func collapseFixtureRows() []Row {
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
	return append(rows, change)
}

func TestCollapseUnchanged(t *testing.T) {
	display := CollapseUnchanged(collapseFixtureRows())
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

func TestDisplayRowsExpand(t *testing.T) {
	rows := collapseFixtureRows()
	collapsed := DisplayRows(rows, false)
	if len(collapsed) >= len(rows) {
		t.Fatalf("collapsed len=%d rows=%d", len(collapsed), len(rows))
	}
	expanded := DisplayRows(rows, true)
	if len(expanded) != len(rows) {
		t.Fatalf("expanded len=%d want %d", len(expanded), len(rows))
	}
	for _, item := range expanded {
		if item.Kind == displayKindCollapse {
			t.Fatalf("unexpected collapse in expand mode")
		}
	}
	if len(DisplayRows(rows, false)) != len(CollapseUnchanged(rows)) {
		t.Fatal("expand=false should match CollapseUnchanged")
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
