package moves

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestCollectWholeLineRuns(t *testing.T) {
	rows := []diff.Row{
		{
			Left:     []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}},
			Right:    []diff.Segment{{Kind: diff.KindUnchanged, Text: "keep"}},
			LeftLine: 1, RightLine: 1,
		},
		{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "func a() {"}},
			Right:    nil,
			LeftLine: 2,
		},
		{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "  return 1"}},
			Right:    nil,
			LeftLine: 3,
		},
		{
			Left:     []diff.Segment{{Kind: diff.KindRemoved, Text: "}"}},
			Right:    nil,
			LeftLine: 4,
		},
		{
			Left:      nil,
			Right:     []diff.Segment{{Kind: diff.KindAdded, Text: "func b() {"}},
			RightLine: 5,
		},
	}
	sides := Collect("a.go", rows)
	if len(sides.Removed) != 1 || len(sides.Removed[0].Lines) != 3 {
		t.Fatalf("removed=%v", sides.Removed)
	}
	if sides.Removed[0].Lines[0].Line != 2 {
		t.Fatalf("line=%d", sides.Removed[0].Lines[0].Line)
	}
	if len(sides.Added) != 1 || len(sides.Added[0].Lines) != 1 {
		t.Fatalf("added=%v", sides.Added)
	}
}

func TestCollectSkipsInlineChanges(t *testing.T) {
	rows := []diff.Row{{
		Left: []diff.Segment{
			{Kind: diff.KindUnchanged, Text: "x = "},
			{Kind: diff.KindRemoved, Text: "1"},
		},
		Right: []diff.Segment{
			{Kind: diff.KindUnchanged, Text: "x = "},
			{Kind: diff.KindAdded, Text: "2"},
		},
		LeftLine: 1, RightLine: 1,
	}}
	sides := Collect("a.go", rows)
	if len(sides.Removed) != 0 || len(sides.Added) != 0 {
		t.Fatalf("expected empty, got %+v", sides)
	}
}
