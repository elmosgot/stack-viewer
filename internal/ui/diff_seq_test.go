package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestOnDiffIgnoresStaleSeq(t *testing.T) {
	model := New("/tmp")
	model.diffSeq = 2
	model.loading = true
	model.diffRows = []diff.Row{
		rowPair(diff.KindUnchanged, "keep", diff.KindUnchanged, "keep"),
	}

	next, _ := model.onDiff(diffMsg{
		seq: 1,
		rows: []diff.Row{
			rowPair(diff.KindRemoved, "stale", diff.KindAdded, "stale"),
		},
	})
	got := next.(Model)
	if !got.loading {
		t.Fatal("stale msg should leave loading true")
	}
	if len(got.diffRows) != 1 || joinLeft(got.diffRows[0]) != "keep" {
		t.Fatalf("stale msg replaced rows: %+v", got.diffRows)
	}
}

func TestOnDiffAcceptsCurrentSeq(t *testing.T) {
	model := New("/tmp")
	model.diffSeq = 3
	model.loading = true
	next, _ := model.onDiff(diffMsg{
		seq: 3,
		rows: []diff.Row{
			rowPair(diff.KindRemoved, "fresh", diff.KindAdded, "fresh"),
		},
	})
	got := next.(Model)
	if got.loading {
		t.Fatal("current seq should clear loading")
	}
	if len(got.diffRows) != 1 || joinLeft(got.diffRows[0]) != "fresh" {
		t.Fatalf("rows=%+v", got.diffRows)
	}
}

func joinLeft(row diff.Row) string {
	out := ""
	for _, segment := range row.Left {
		out += segment.Text
	}
	return out
}
