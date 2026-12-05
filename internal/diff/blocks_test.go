package diff

import "testing"

func sampleBlocks() []DisplayRow {
	unchanged := DisplayRow{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: "a"}},
			Right: []Segment{{Kind: KindUnchanged, Text: "a"}},
		},
	}
	change := DisplayRow{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindRemoved, Text: "x"}},
			Right: []Segment{{Kind: KindAdded, Text: "y"}},
		},
	}
	return []DisplayRow{unchanged, change, change, unchanged, change}
}

func TestChangeBlockStarts(t *testing.T) {
	starts := ChangeBlockStarts(sampleBlocks())
	if len(starts) != 2 || starts[0] != 1 || starts[1] != 4 {
		t.Fatalf("starts=%v", starts)
	}
}

func TestNextPrevChangeBlock(t *testing.T) {
	display := sampleBlocks()
	if NextChangeBlock(display, 1) != 4 {
		t.Fatal("next")
	}
	if PrevChangeBlock(display, 4) != 1 {
		t.Fatal("prev")
	}
	if NextChangeBlock(display, 4) != -1 {
		t.Fatal("no next")
	}
	if PrevChangeBlock(display, 1) != -1 {
		t.Fatal("no prev")
	}
}

func TestFirstLastChangeBlock(t *testing.T) {
	display := sampleBlocks()
	if FirstChangeBlock(display) != 1 {
		t.Fatal("first")
	}
	if LastChangeBlock(display) != 4 {
		t.Fatal("last")
	}
	onlyUnchanged := []DisplayRow{
		{
			Kind: displayKindRow,
			Row: Row{
				Left:  []Segment{{Kind: KindUnchanged, Text: "a"}},
				Right: []Segment{{Kind: KindUnchanged, Text: "a"}},
			},
		},
	}
	if FirstChangeBlock(onlyUnchanged) != -1 || LastChangeBlock(onlyUnchanged) != -1 {
		t.Fatal("none")
	}
}

func TestChangeBlockStartsSplitsMoved(t *testing.T) {
	// New-file style: contiguous added rows with a moved region in the middle.
	display := []DisplayRow{
		addedRow("a", false),
		addedRow("b", false),
		addedRow("moved1", true),
		addedRow("moved2", true),
		addedRow("c", false),
		addedRow("moved3", true),
	}
	starts := ChangeBlockStarts(display)
	want := []int{0, 2, 4, 5}
	if len(starts) != len(want) {
		t.Fatalf("starts=%v want %v", starts, want)
	}
	for i := range want {
		if starts[i] != want[i] {
			t.Fatalf("starts=%v want %v", starts, want)
		}
	}
	start, end := ChangeBlockBounds(display, 1)
	if start != 2 || end != 4 {
		t.Fatalf("moved bounds=%d,%d", start, end)
	}
}

func TestChangeBlockStartsSplitsMovedDeleted(t *testing.T) {
	display := []DisplayRow{
		removedRow("a", false),
		removedRow("moved", true),
		removedRow("b", false),
	}
	starts := ChangeBlockStarts(display)
	if len(starts) != 3 || starts[0] != 0 || starts[1] != 1 || starts[2] != 2 {
		t.Fatalf("starts=%v", starts)
	}
}

func addedRow(text string, moved bool) DisplayRow {
	return DisplayRow{
		Kind: displayKindRow,
		Row: Row{
			Right:      []Segment{{Kind: KindAdded, Text: text}},
			MovedRight: moved,
		},
	}
}

func removedRow(text string, moved bool) DisplayRow {
	return DisplayRow{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindRemoved, Text: text}},
			MovedLeft: moved,
		},
	}
}
