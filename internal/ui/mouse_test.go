package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestMouseWheelModifiers(t *testing.T) {
	model := sideScrollFixture(80)
	model.width, model.height = 100, 24
	model.focus = focusDiff
	leftW, _ := model.paneWidths()
	got, _ := model.onMouse(wheelMsg(leftW+1, false, true, false))
	m := got.(Model)
	if m.rightOffset != wheelScrollRows {
		t.Fatalf("alt wheel offset=%d", m.rightOffset)
	}
	rightAbs := m.diffScroll + m.rightOffset
	got, _ = m.onMouse(wheelMsg(leftW+1, true, true, false))
	m = got.(Model)
	if m.diffScroll != wheelScrollRows || m.diffScroll+m.rightOffset != rightAbs {
		t.Fatalf("ctrl+alt left=%d abs=%d", m.diffScroll, m.diffScroll+m.rightOffset)
	}
	m.rightOffset, m.diffScroll = 2, 1
	got, _ = m.onMouse(wheelMsg(leftW+1, false, false, false))
	m = got.(Model)
	if m.rightOffset != 2 || m.diffScroll != 1+wheelScrollRows {
		t.Fatalf("plain wheel scroll=%d offset=%d", m.diffScroll, m.rightOffset)
	}
}

func TestMouseDragResizesLeft(t *testing.T) {
	model := Model{width: 100, height: 24}
	leftW, _ := model.paneWidths()
	got, _ := model.onMouse(tea.MouseMsg{
		X: leftW, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingSplit {
		t.Fatal("expected drag start")
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: 45, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.leftWidth != 45 {
		t.Fatalf("leftWidth=%d want 45", m.leftWidth)
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: 45, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.draggingSplit {
		t.Fatal("expected drag end")
	}
	if m.leftWidth != 45 {
		t.Fatalf("width after release=%d", m.leftWidth)
	}
}

func TestMouseDragResizesSourcesSplit(t *testing.T) {
	model := Model{width: 100, height: 24}
	divY := model.sourcesFilesDividerY()
	got, _ := model.onMouse(tea.MouseMsg{
		X: 5, Y: divY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingSourcesSplit {
		t.Fatal("expected sources split drag start")
	}
	if m.draggingSplit {
		t.Fatal("column drag should not start")
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: 5, Y: 14, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.sourcesHeight != 13 {
		t.Fatalf("sourcesHeight=%d want 13", m.sourcesHeight)
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: 5, Y: 14, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.draggingSourcesSplit {
		t.Fatal("expected drag end")
	}
	if m.sourcesHeight != 13 {
		t.Fatalf("height after release=%d", m.sourcesHeight)
	}
}

func TestMouseColumnDragWinsAtCorner(t *testing.T) {
	model := Model{width: 100, height: 24}
	leftW, _ := model.paneWidths()
	divY := model.sourcesFilesDividerY()
	got, _ := model.onMouse(tea.MouseMsg{
		X: leftW, Y: divY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingSplit || m.draggingSourcesSplit {
		t.Fatalf("want column drag only: split=%v sources=%v", m.draggingSplit, m.draggingSourcesSplit)
	}
}

func TestMouseDragResizesDiffHalf(t *testing.T) {
	model := Model{
		width: 100, height: 24, focus: focusDiff,
		files:   []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		fileIdx: 0,
	}
	divX := model.diffHalfDividerX()
	got, _ := model.onMouse(tea.MouseMsg{
		X: divX, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingDiffSplit {
		t.Fatal("expected diff half drag start")
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: divX + 10, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.diffLeftHalf == 0 {
		t.Fatal("expected non-zero diffLeftHalf after drag")
	}
	got, _ = m.onMouse(tea.MouseMsg{
		X: divX + 10, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.draggingDiffSplit {
		t.Fatal("expected drag end")
	}
}

func TestMouseDiffSplitHitUsesLineNrStrip(t *testing.T) {
	model := Model{
		width: 100, height: 24, focus: focusDiff,
		files:   []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		fileIdx: 0,
	}
	divX := model.diffHalfDividerX()
	got, _ := model.onMouse(tea.MouseMsg{
		X: divX + 4, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingDiffSplit {
		t.Fatal("press inside 5-col line-nr strip should start drag")
	}
	got, _ = model.onMouse(tea.MouseMsg{
		X: divX + diffLineNrHitCols, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m = got.(Model)
	if m.draggingDiffSplit {
		t.Fatal("press past line-nr strip should not start drag")
	}
}

func TestMouseCtrlDragSnapsDiffHalfToCenter(t *testing.T) {
	model := Model{
		width: 100, height: 24, focus: focusDiff,
		files:   []source.FileInfo{{Path: "a.go", Status: source.StatusModify}},
		fileIdx: 0, diffLeftHalf: 55,
	}
	divX := model.diffHalfDividerX()
	got, _ := model.onMouse(tea.MouseMsg{
		X: divX, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft,
	})
	m := got.(Model)
	if !m.draggingDiffSplit {
		t.Fatal("expected diff half drag start")
	}
	leftW, rightW := m.paneWidths()
	innerW := paneInnerWidth(rightW)
	centerX := leftW + 2 + innerW/2
	got, _ = m.onMouse(tea.MouseMsg{
		X: centerX, Action: tea.MouseActionMotion, Button: tea.MouseButtonLeft, Ctrl: true,
	})
	m = got.(Model)
	if m.diffLeftHalf != 0 {
		t.Fatalf("ctrl snap near center: diffLeftHalf=%d want 0", m.diffLeftHalf)
	}
}

func TestMouseWheelOnLeftIgnoredWhenDiffFocused(t *testing.T) {
	model := sideScrollFixture(80)
	model.width, model.height = 100, 24
	model.focus = focusDiff
	model.diffScroll = 4
	got, _ := model.onMouse(wheelMsg(0, false, false, false))
	m := got.(Model)
	if m.diffScroll != 4 {
		t.Fatalf("left wheel should ignore: scroll=%d", m.diffScroll)
	}
}

func TestMouseWheelScrollsSourcesViewOnly(t *testing.T) {
	local := make([]source.Entry, 0, 40)
	for i := 0; i < 40; i++ {
		local = append(local, source.Entry{
			Kind: source.KindWorking, ID: "w", Label: "row", Available: true,
		})
	}
	model := Model{
		width: 100, height: 16, focus: focusSources, stackLoaded: true,
		stack:    source.Stack{Root: "main", Local: local},
		expanded: map[string]bool{localGroupKey: true},
	}
	model.entryIdx = firstSelectableRow(model.sourceRows())
	wantIdx := model.entryIdx
	got, _ := model.onMouse(wheelMsg(0, false, false, false))
	m := got.(Model)
	if m.entryIdx != wantIdx {
		t.Fatalf("wheel should keep entryIdx=%d got %d", wantIdx, m.entryIdx)
	}
	if m.entryScroll != wheelScrollRows {
		t.Fatalf("entryScroll=%d want %d", m.entryScroll, wheelScrollRows)
	}
	got, _ = m.onMouse(wheelMsg(0, false, false, true))
	m = got.(Model)
	if m.entryIdx != wantIdx || m.entryScroll != 0 {
		t.Fatalf("wheel up idx=%d scroll=%d", m.entryIdx, m.entryScroll)
	}
}

func TestMouseWheelOnDiffScrollsWhenSourcesFocused(t *testing.T) {
	model := sideScrollFixture(80)
	model.width, model.height = 100, 24
	model.focus = focusSources
	model.diffScroll = 1
	leftW, _ := model.paneWidths()
	got, _ := model.onMouse(wheelMsg(leftW+2, false, false, false))
	m := got.(Model)
	if m.diffScroll != 1+wheelScrollRows {
		t.Fatalf("diff wheel scroll=%d", m.diffScroll)
	}
}

func TestMouseWheelScrollsFilesViewOnly(t *testing.T) {
	files := make([]source.FileInfo, 0, 40)
	for i := 0; i < 40; i++ {
		files = append(files, source.FileInfo{Path: "f.go", Status: source.StatusModify})
	}
	model := Model{
		width: 100, height: 16, focus: focusFiles,
		files: files, fileIdx: 0, fileRowIdx: 0,
		expanded: map[string]bool{},
	}
	// Root files have no dir header; force enough rows via expanded empty + flat paths.
	sourcesH, _ := model.leftSplitHeights()
	down := wheelMsg(0, false, false, false)
	down.Y = 1 + sourcesH + 1
	got, _ := model.onMouse(down)
	m := got.(Model)
	if m.fileIdx != 0 || m.fileRowIdx != 0 {
		t.Fatalf("wheel should keep selection fileIdx=%d fileRowIdx=%d", m.fileIdx, m.fileRowIdx)
	}
	if m.fileScroll != wheelScrollRows {
		t.Fatalf("fileScroll=%d want %d", m.fileScroll, wheelScrollRows)
	}
	up := wheelMsg(0, false, false, true)
	up.Y = down.Y
	got, _ = m.onMouse(up)
	m = got.(Model)
	if m.fileIdx != 0 || m.fileScroll != 0 {
		t.Fatalf("wheel up fileIdx=%d scroll=%d", m.fileIdx, m.fileScroll)
	}
}
