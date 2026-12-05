package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFilterSourcesReducesList(t *testing.T) {
	model := findListFixture()
	model.focus = focusSources
	got, _ := model.openFind()
	m := got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("stash")})
	m = got.(Model)
	entries := m.filteredEntries()
	if len(entries) != 1 || entries[0].Label != "stash@{0}" {
		t.Fatalf("filtered=%v", entries)
	}
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)
	if m.findActive || m.sourceFilter != "stash" {
		t.Fatalf("enter should keep filter: active=%v filter=%q", m.findActive, m.sourceFilter)
	}
	got, _ = m.openFind()
	m = got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyEsc})
	m = got.(Model)
	if m.sourceFilter != "" || len(m.filteredEntries()) != 3 {
		t.Fatalf("esc should clear filter: %q len=%d", m.sourceFilter, len(m.filteredEntries()))
	}
}

func TestMoveEntryEmptyFilterNoPanic(t *testing.T) {
	model := findListFixture()
	model.focus = focusSources
	got, _ := model.openFind()
	m := got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzzz")})
	m = got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)
	if m.entryIdx != -1 || len(m.filteredEntries()) != 0 {
		t.Fatalf("entryIdx=%d len=%d", m.entryIdx, len(m.filteredEntries()))
	}
	got, _ = m.move(1)
	m = got.(Model)
	if m.entryIdx != -1 {
		t.Fatalf("after down entryIdx=%d", m.entryIdx)
	}
}

func TestFilterFilesReducesList(t *testing.T) {
	model := findListFixture()
	model.focus = focusFiles
	got, _ := model.openFind()
	m := got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hooks")})
	m = got.(Model)
	files := m.filteredFiles()
	if len(files) != 1 || files[0].Path != "hooks.ts" {
		t.Fatalf("files=%v", files)
	}
}

func TestDiffFindJumpsAndCycles(t *testing.T) {
	model := findDiffFixture()
	model.focus = focusDiff
	model.height = 40
	got, _ := model.openFind()
	m := got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("needle")})
	m = got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)
	matches := m.findDiffMatches()
	if len(matches) != 2 {
		t.Fatalf("matches=%v", matches)
	}
	if m.findMatchIdx != 0 {
		t.Fatalf("idx=%d", m.findMatchIdx)
	}
	got, _ = m.jumpFind(1)
	m = got.(Model)
	if m.findMatchIdx != 1 || m.status != "find: 2/2" {
		t.Fatalf("next idx=%d status=%q", m.findMatchIdx, m.status)
	}
	got, _ = m.jumpFind(1)
	m = got.(Model)
	if m.findMatchIdx != 0 {
		t.Fatalf("wrap idx=%d", m.findMatchIdx)
	}
	got, _ = m.jumpFind(-1)
	m = got.(Model)
	if m.findMatchIdx != 1 {
		t.Fatalf("prev wrap idx=%d", m.findMatchIdx)
	}
}

func TestDiffFindNoMatches(t *testing.T) {
	model := findDiffFixture()
	model.focus = focusDiff
	got, _ := model.openFind()
	m := got.(Model)
	got, _ = m.onFindKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzzz")})
	m = got.(Model)
	if m.status != "no matches" || m.findMatchIdx != -1 {
		t.Fatalf("status=%q idx=%d", m.status, m.findMatchIdx)
	}
}

func TestDiffFindClearsOnFileSwitch(t *testing.T) {
	model := findDiffFixture()
	model.focus = focusDiff
	model.diffFind = "needle"
	model.findMatchIdx = 0
	model.files = []source.FileInfo{
		{Path: "a.go", Status: source.StatusModify},
		{Path: "b.go", Status: source.StatusModify},
	}
	got, _ := model.moveFile(1)
	m := got.(Model)
	if m.diffFind != "" || m.findMatchIdx != -1 {
		t.Fatalf("file switch should clear find: %q idx=%d", m.diffFind, m.findMatchIdx)
	}
}
