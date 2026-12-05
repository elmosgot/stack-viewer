package ui

import "testing"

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
