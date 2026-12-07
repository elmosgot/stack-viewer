package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMouseWheelModifiers(t *testing.T) {
	model := sideScrollFixture(80)
	model.width, model.height = 100, 24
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

func TestMouseWheelOnLeftIgnored(t *testing.T) {
	model := sideScrollFixture(80)
	model.width, model.height = 100, 24
	model.diffScroll = 4
	got, _ := model.onMouse(wheelMsg(0, false, false, false))
	m := got.(Model)
	if m.diffScroll != 4 {
		t.Fatalf("left wheel should ignore: scroll=%d", m.diffScroll)
	}
}
