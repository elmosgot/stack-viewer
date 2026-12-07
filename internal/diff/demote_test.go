package diff

import (
	"os"
	"strings"
	"testing"
)

func TestDemoteSameRowEqualChange(t *testing.T) {
	text := "        $source->delete($storageKey);"
	rows := []Row{{
		Left:  []Segment{{Kind: KindRemoved, Text: text}},
		Right: []Segment{{Kind: KindAdded, Text: text}},
	}}
	got := demoteEqualChangeRows(rows)
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	if !rowIsUnchanged(got[0]) {
		t.Fatalf("expected unchanged: %+v", got[0])
	}
	if joinSegments(got[0].Left) != text || joinSegments(got[0].Right) != text {
		t.Fatalf("text lost: %+v", got[0])
	}
}

func TestDemoteCrossRunInsertAbove(t *testing.T) {
	line := "        $source->delete($storageKey);"
	rows := []Row{
		{Left: []Segment{{Kind: KindRemoved, Text: line}}},
		{Right: []Segment{{Kind: KindAdded, Text: "        if (!$this->blobSha256->match($source, $target, $storageKey)) {"}}},
		{Right: []Segment{{Kind: KindAdded, Text: "            $this->deleteBlobIfPresent($target, $storageKey);"}}},
		{Right: []Segment{{Kind: KindAdded, Text: "            throw new RuntimeException('x');"}}},
		{Right: []Segment{{Kind: KindAdded, Text: "        }"}}},
		{Right: []Segment{{Kind: KindAdded, Text: line}}},
	}
	got := demoteEqualChangeRows(rows)
	var rem, add, unchanged int
	for _, row := range got {
		lj, rj := joinSegments(row.Left), joinSegments(row.Right)
		if strings.Contains(lj, "$source->delete($storageKey)") && hasAnyKind(row.Left, KindRemoved) {
			rem++
		}
		if strings.Contains(rj, "$source->delete($storageKey)") && hasAnyKind(row.Right, KindAdded) {
			add++
		}
		if strings.Contains(lj, "$source->delete($storageKey)") && rowIsUnchanged(row) {
			unchanged++
		}
	}
	if rem != 0 || add != 0 {
		t.Fatalf("still -/+ rem=%d add=%d rows=%+v", rem, add, got)
	}
	if unchanged != 1 {
		t.Fatalf("unchanged delete lines=%d want 1", unchanged)
	}
	// Inserted if-header must remain added.
	foundIf := false
	for _, row := range got {
		if hasAnyKind(row.Right, KindAdded) && strings.Contains(joinSegments(row.Right), "blobSha256->match") {
			foundIf = true
		}
	}
	if !foundIf {
		t.Fatalf("lost inserted if block: %+v", got)
	}
}

func TestDemoteKeepsRealReplace(t *testing.T) {
	rows := []Row{{
		Left:  []Segment{{Kind: KindRemoved, Text: "oldName();"}},
		Right: []Segment{{Kind: KindAdded, Text: "newName();"}},
	}}
	got := demoteEqualChangeRows(rows)
	if len(got) != 1 || rowIsUnchanged(got[0]) {
		t.Fatalf("should keep replace: %+v", got)
	}
}

func TestScrubEmptyAddedKeepsDeleteLineUnchanged(t *testing.T) {
	// jbdiff shape for DocumentBlobRelocationService insert-above.
	line := "        $source->delete($storageKey);"
	rows := []Row{{
		Left:  []Segment{{Kind: KindUnchanged, Text: line}},
		Right: []Segment{{Kind: KindAdded, Text: ""}, {Kind: KindUnchanged, Text: line}},
	}}
	got := demoteEqualChangeRows(rows)
	if len(got) != 1 || !rowIsUnchanged(got[0]) {
		t.Fatalf("expected unchanged after scrub: %+v", got)
	}
	display := ExpandUnified([]DisplayRow{{Kind: displayKindRow, Row: got[0]}})
	if len(display) != 1 || display[0].Unified != UnifiedContext {
		t.Fatalf("unified should be context: %+v", display)
	}
}

func TestCompareRelocationServiceNoDualDeleteLine(t *testing.T) {
	before, err := os.ReadFile("/tmp/rel_b.php")
	if err != nil {
		t.Skip(err)
	}
	after, err := os.ReadFile("/tmp/rel_a.php")
	if err != nil {
		t.Skip(err)
	}
	result, err := Compare(string(before), string(after), "trim")
	if err != nil {
		t.Fatal(err)
	}
	display := ExpandUnified(CollapseUnchanged(result.Rows))
	var rem, add int
	for _, item := range display {
		text := joinSegments(item.Row.Left) + joinSegments(item.Row.Right)
		if !strings.Contains(text, "$source->delete($storageKey);") || strings.Contains(text, "filesystem") {
			continue
		}
		switch item.Unified {
		case UnifiedRemoved:
			rem++
		case UnifiedAdded:
			add++
		}
	}
	if rem != 0 || add != 0 {
		t.Fatalf("delete line still -/+ rem=%d add=%d", rem, add)
	}
}
