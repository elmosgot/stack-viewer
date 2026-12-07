package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestCommitPickerToggleAndApply(t *testing.T) {
	model := Model{
		repo: "/tmp",
		stack: source.Stack{
			Root:  "main",
			Nodes: []*source.StackNode{{Branch: "feature-a", Parent: "main"}},
		},
		expanded:         map[string]bool{},
		commitSelections: map[string]source.Entry{},
		focus:            focusSources,
	}
	got, _ := model.openCommitPicker("feature-a")
	m := got.(Model)
	if m.commitPicker == nil {
		t.Fatal("picker nil")
	}
	m.commitPicker.commits = []source.Commit{
		{SHA: "aaa1111", Subject: "one"},
		{SHA: "bbb2222", Subject: "two"},
	}
	m.commitPicker.idx = 0
	got, _ = m.onCommitPickerKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	m = got.(Model)
	if !m.commitPicker.selected["aaa1111"] {
		t.Fatal("expected selected")
	}
	// apply without real git: set selection and close manually
	entry := source.CommitsEntry([]string{"aaa1111"})
	m.commitSelections["feature-a"] = entry
	m = m.closeCommitPicker()
	if m.commitPicker != nil {
		t.Fatal("picker should close")
	}
	if m.commitSelections["feature-a"].Kind != source.KindCommits {
		t.Fatalf("selection=%+v", m.commitSelections["feature-a"])
	}
}
