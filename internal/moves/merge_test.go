package moves

import "testing"

func TestMergeFillsGapsAndMarksFuzzy(t *testing.T) {
	files := []FileSides{
		{Path: "a.php", Removed: []Run{block(10,
			"lineA", "gap1", "gap2", "lineB", "exact", "gap3", "lineC",
		)}},
		{Path: "b.php", Added: []Run{block(20,
			"lineA2", "gap1b", "gap2b", "lineB2", "exact2", "gap3b", "lineC2",
		)}},
	}
	index := newIndex()
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 10},
		Key{Path: "b.php", Side: SideAdded, Line: 20},
	)
	index.link(
		Key{Path: "a.php", Side: SideRemoved, Line: 14},
		Key{Path: "b.php", Side: SideAdded, Line: 24},
	)
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 16},
		Key{Path: "b.php", Side: SideAdded, Line: 26},
	)
	mergeFuzzyRegions(files, index)
	for line := 10; line <= 16; line++ {
		target, ok := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: line})
		if !ok || !target.Fuzzy || target.Path != "b.php" {
			t.Fatalf("rem %d: ok=%v target=%v", line, ok, target)
		}
	}
	for line := 20; line <= 26; line++ {
		target, ok := index.Lookup(Key{Path: "b.php", Side: SideAdded, Line: line})
		if !ok || !target.Fuzzy || target.Path != "a.php" {
			t.Fatalf("add %d: ok=%v target=%v", line, ok, target)
		}
	}
	exact, _ := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: 14})
	if !exact.Fuzzy {
		t.Fatal("exact line inside edited region should become fuzzy")
	}
}

func TestMergeKeepsPureExact(t *testing.T) {
	files := []FileSides{
		{Path: "a.php", Removed: []Run{block(1, "a", "b", "c", "d")}},
		{Path: "b.php", Added: []Run{block(1, "a", "b", "c", "d")}},
	}
	index := newIndex()
	for i := 1; i <= 4; i++ {
		index.link(
			Key{Path: "a.php", Side: SideRemoved, Line: i},
			Key{Path: "b.php", Side: SideAdded, Line: i},
		)
	}
	mergeFuzzyRegions(files, index)
	target, ok := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: 1})
	if !ok || target.Fuzzy {
		t.Fatalf("pure exact should stay non-fuzzy: %v ok=%v", target, ok)
	}
}

func TestMergeSplitsOnLargeGap(t *testing.T) {
	files := []FileSides{
		{Path: "a.php", Removed: []Run{block(1,
			"a1", "a2", "a3", "a4",
			"x", "x", "x", "x", "x", "x", "x",
			"b1", "b2", "b3", "b4",
		)}},
		{Path: "b.php", Added: []Run{block(1,
			"a1", "a2", "a3", "a4",
			"y", "y", "y", "y", "y", "y", "y",
			"b1", "b2", "b3", "b4",
		)}},
	}
	index := newIndex()
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 1},
		Key{Path: "b.php", Side: SideAdded, Line: 1},
	)
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 4},
		Key{Path: "b.php", Side: SideAdded, Line: 4},
	)
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 12},
		Key{Path: "b.php", Side: SideAdded, Line: 12},
	)
	index.linkFuzzy(
		Key{Path: "a.php", Side: SideRemoved, Line: 15},
		Key{Path: "b.php", Side: SideAdded, Line: 15},
	)
	mergeFuzzyRegions(files, index)
	if _, ok := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: 8}); ok {
		t.Fatal("gap between regions should stay unlinked")
	}
	if _, ok := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: 2}); !ok {
		t.Fatal("first region should fill")
	}
	if _, ok := index.Lookup(Key{Path: "a.php", Side: SideRemoved, Line: 13}); !ok {
		t.Fatal("second region should fill")
	}
}
