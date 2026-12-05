package diff

import "testing"

func TestDisplayIndexForNewLine(t *testing.T) {
	display := sampleBlocks()
	// rows: unchanged(1), change(2), change(3), unchanged(4), change(5) on new side
	if DisplayIndexForNewLine(display, 1) != 0 {
		t.Fatal("line 1")
	}
	if DisplayIndexForNewLine(display, 2) != 1 {
		t.Fatal("line 2")
	}
	if DisplayIndexForNewLine(display, 4) != 3 {
		t.Fatal("line 4")
	}
	if DisplayIndexForNewLine(display, 99) != -1 {
		t.Fatal("missing")
	}
}
