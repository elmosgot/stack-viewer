package ui

import "testing"

func TestPaneListRows(t *testing.T) {
	if got := paneListRows(10); got != 7 {
		t.Fatalf("paneListRows(10)=%d want 7", got)
	}
	if got := paneListRows(3); got != 1 {
		t.Fatalf("paneListRows(3)=%d want 1", got)
	}
}

func TestBodyHeightFitsChrome(t *testing.T) {
	model := Model{height: 24}
	bodyH := model.bodyHeight()
	if bodyH+3 > 24 {
		t.Fatalf("overflow: body=%d chrome=3 terminal=24", bodyH)
	}
}

func TestPaneWidthsFitTerminal(t *testing.T) {
	model := Model{width: 30}
	leftW, rightW := model.paneWidths()
	if leftW+rightW != 30 {
		t.Fatalf("left=%d right=%d sum=%d", leftW, rightW, leftW+rightW)
	}
	model.width = 100
	leftW, rightW = model.paneWidths()
	if leftW != 30 {
		t.Fatalf("wide left=%d want 30", leftW)
	}
	if rightW < 24 {
		t.Fatalf("wide right=%d want >=24", rightW)
	}
	model.width = 32
	leftW, rightW = model.paneWidths()
	if rightW != 24 {
		t.Fatalf("min-right right=%d want 24", rightW)
	}
	if leftW != 8 {
		t.Fatalf("min-right left=%d want 8", leftW)
	}
	model.width = 10
	leftW, rightW = model.paneWidths()
	if leftW+rightW != 10 {
		t.Fatalf("narrow: left=%d right=%d", leftW, rightW)
	}
}

func TestPaneWidthsPreferredLeft(t *testing.T) {
	model := Model{width: 100, leftWidth: 40}
	leftW, rightW := model.paneWidths()
	if leftW != 40 || rightW != 60 {
		t.Fatalf("left=%d right=%d", leftW, rightW)
	}
	model.leftWidth = 90
	leftW, rightW = model.paneWidths()
	if rightW != minRightWidth {
		t.Fatalf("right=%d want %d", rightW, minRightWidth)
	}
	if leftW != 100-minRightWidth {
		t.Fatalf("left=%d want %d", leftW, 100-minRightWidth)
	}
}

func TestResizeLeftGrowsAndClamps(t *testing.T) {
	model := Model{width: 100}
	cur, _ := model.paneWidths()
	got := model.resizeLeft(leftResizeStep)
	leftW, _ := got.paneWidths()
	if leftW != cur+leftResizeStep || got.leftWidth != leftW {
		t.Fatalf("grew: cur=%d left=%d stored=%d", cur, leftW, got.leftWidth)
	}
	got = Model{width: 100, leftWidth: 90}.resizeLeft(20)
	leftW, rightW := got.paneWidths()
	if rightW != minRightWidth || leftW != 100-minRightWidth {
		t.Fatalf("clamp: left=%d right=%d", leftW, rightW)
	}
	got = Model{width: 100, leftWidth: 20}.resizeLeft(-20)
	leftW, _ = got.paneWidths()
	if leftW != minLeftWidth {
		t.Fatalf("min left=%d want %d", leftW, minLeftWidth)
	}
}

func TestSetSourcesHeightClamps(t *testing.T) {
	model := Model{width: 100, height: 24}
	bodyH := model.bodyHeight()
	got := model.setSourcesHeight(2)
	sourcesH, filesH := got.leftSplitHeights()
	if sourcesH != minSourcesHeight || got.sourcesHeight != minSourcesHeight {
		t.Fatalf("min sources=%d stored=%d", sourcesH, got.sourcesHeight)
	}
	if filesH != bodyH-minSourcesHeight {
		t.Fatalf("files=%d want %d", filesH, bodyH-minSourcesHeight)
	}
	got = model.setSourcesHeight(bodyH)
	sourcesH, filesH = got.leftSplitHeights()
	if filesH != minFilesHeight || sourcesH != bodyH-minFilesHeight {
		t.Fatalf("max clamp sources=%d files=%d body=%d", sourcesH, filesH, bodyH)
	}
	if got.sourcesHeight != sourcesH {
		t.Fatalf("stored=%d want %d", got.sourcesHeight, sourcesH)
	}
}

func TestClampDiffScrollHelper(t *testing.T) {
	if got := clampScroll(50, 10, 5); got != 5 {
		t.Fatalf("got %d want 5", got)
	}
	if got := clampScroll(2, 10, 20); got != 0 {
		t.Fatalf("short list got %d", got)
	}
}

func TestDiffVisibleRowsMatchesPane(t *testing.T) {
	model := Model{height: 24}
	want := paneListRows(model.bodyHeight())
	if got := model.diffVisibleRows(); got != want {
		t.Fatalf("diffVisibleRows=%d want paneListRows %d", got, want)
	}
}

func TestScrollDiffReachesLastLine(t *testing.T) {
	model := sideScrollFixture(53)
	model.width, model.height = 100, 24
	visible := model.diffVisibleRows()
	got := model.scrollDiff(1000)
	wantScroll := 53 - visible
	if wantScroll < 0 {
		wantScroll = 0
	}
	if got.diffScroll != wantScroll {
		t.Fatalf("scroll=%d want %d (visible=%d)", got.diffScroll, wantScroll, visible)
	}
	if got.diffScroll+visible < 53 {
		t.Fatalf("window ends at %d, need cover 53", got.diffScroll+visible)
	}
}
