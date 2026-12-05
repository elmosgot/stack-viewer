package diff

import "testing"

func TestChangeBlockIndexAndBounds(t *testing.T) {
	display := sampleBlocks()
	if ChangeBlockIndex(display, 0) != -1 {
		t.Fatal("unchanged row")
	}
	if ChangeBlockIndex(display, 1) != 0 || ChangeBlockIndex(display, 2) != 0 {
		t.Fatal("first block rows")
	}
	if ChangeBlockIndex(display, 4) != 1 {
		t.Fatal("second block")
	}

	start, end := ChangeBlockBounds(display, 0)
	if start != 1 || end != 3 {
		t.Fatalf("bounds0=%d,%d", start, end)
	}
	start, end = ChangeBlockBounds(display, 1)
	if start != 4 || end != 5 {
		t.Fatalf("bounds1=%d,%d", start, end)
	}
	start, end = ChangeBlockBounds(display, 9)
	if start != -1 || end != -1 {
		t.Fatalf("invalid=%d,%d", start, end)
	}
}
