package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLegendToggleAndEsc(t *testing.T) {
	model := Model{width: 100, height: 40}
	got, _ := model.onKey(keyMsg("i"))
	m := got.(Model)
	if !m.legendActive {
		t.Fatal("i should open legend")
	}
	view := m.View()
	if !strings.Contains(view, "Legend") {
		t.Fatalf("missing Legend title: %q", view)
	}
	if !strings.Contains(view, "merged into default") {
		t.Fatalf("missing branch M meaning: %q", view)
	}
	if !strings.Contains(view, "added") || !strings.Contains(view, "modified") ||
		!strings.Contains(view, "deleted") {
		t.Fatalf("missing file A/M/D meanings: %q", view)
	}
	if !strings.Contains(view, "stack-viewer") {
		t.Fatalf("dimmed background should keep UI text: %q", view)
	}
	if !strings.Contains(view, "Hotkeys") {
		t.Fatalf("missing Hotkeys section: %q", view)
	}
	if !strings.Contains(view, "cycle focus") || !strings.Contains(view, "refresh") ||
		!strings.Contains(view, "quit") {
		t.Fatalf("missing hotkey blurbs: %q", view)
	}
	got, _ = m.onKey(keyMsg("i"))
	m = got.(Model)
	if m.legendActive {
		t.Fatal("second i should close legend")
	}
	m.legendActive = true
	got, _ = m.onKey(tea.KeyMsg{Type: tea.KeyEsc})
	m = got.(Model)
	if m.legendActive {
		t.Fatal("esc should close legend")
	}
}

func TestHelpMentionsLegend(t *testing.T) {
	if !strings.Contains(helpLine(), "i legend") {
		t.Fatalf("help missing i legend: %q", helpLine())
	}
}
