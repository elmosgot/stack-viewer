package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestGotoPromptAcceptsDigitsAndJumps(t *testing.T) {
	model := New("/tmp")
	model.height = 40
	model.diffRows = []diff.Row{
		jumpRowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"),
		jumpRowPair(diff.KindRemoved, "x", diff.KindAdded, "y"),
		jumpRowPair(diff.KindUnchanged, "b", diff.KindUnchanged, "b"),
		jumpRowPair(diff.KindRemoved, "u", diff.KindAdded, "v"),
	}
	model.changeBlockIdx = 0

	next, _ := model.openGoto()
	got := next.(Model)
	if !got.gotoActive {
		t.Fatal("goto inactive")
	}

	next, _ = got.onGotoKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("4")})
	got = next.(Model)
	if got.gotoInput != "4" {
		t.Fatalf("input=%q", got.gotoInput)
	}

	next, _ = got.onGotoKey(tea.KeyMsg{Type: tea.KeyEnter})
	got = next.(Model)
	if got.gotoActive {
		t.Fatal("should close")
	}
	display := diff.CollapseUnchanged(got.diffRows)
	index := diff.DisplayIndexForNewLine(display, 4)
	if index < 0 {
		t.Fatal("line 4 missing")
	}
	want := scrollToChangeBlock(0, index, len(display), got.diffVisibleRows())
	if got.diffScroll != want {
		t.Fatalf("scroll=%d want %d", got.diffScroll, want)
	}
}

func TestGotoInvalidLine(t *testing.T) {
	model := New("/tmp")
	model.diffRows = []diff.Row{
		jumpRowPair(diff.KindUnchanged, "a", diff.KindUnchanged, "a"),
	}
	model.gotoActive = true
	model.gotoInput = "99"
	next, _ := model.submitGoto()
	got := next.(Model)
	if got.status != "invalid line" {
		t.Fatalf("status=%q", got.status)
	}
}
