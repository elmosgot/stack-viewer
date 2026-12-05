package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestOpenGotoUsesPRModeInPRGroup(t *testing.T) {
	model := New("/tmp")
	model.group = groupPR
	model.focus = focusSources
	next, _ := model.openGoto()
	got := next.(Model)
	if !got.gotoPR || !got.gotoActive {
		t.Fatalf("gotoPR=%v active=%v", got.gotoPR, got.gotoActive)
	}
}

func TestOpenGotoKeepsLineModeOnDiffInPRGroup(t *testing.T) {
	model := New("/tmp")
	model.group = groupPR
	model.focus = focusDiff
	next, _ := model.openGoto()
	got := next.(Model)
	if got.gotoPR {
		t.Fatal("diff focus should use line goto")
	}
}

func TestSubmitGotoPRSelectsExisting(t *testing.T) {
	model := New("/tmp")
	model.group = groupPR
	model.focus = focusSources
	model.entries = []source.Entry{
		{Kind: source.KindPR, ID: "812", Label: "#812 SharePoint", Available: true},
		{Kind: source.KindPR, ID: "900", Label: "#900 Other", Available: true},
	}
	model.gotoActive = true
	model.gotoPR = true
	model.gotoInput = "812"
	next, cmd := model.submitGoto()
	got := next.(Model)
	if got.entryIdx != 0 {
		t.Fatalf("entryIdx=%d", got.entryIdx)
	}
	if !got.loading || cmd == nil {
		t.Fatal("expected load")
	}
}

func TestSubmitGotoPRInvalid(t *testing.T) {
	model := New("/tmp")
	model.gotoPR = true
	model.gotoActive = true
	model.gotoInput = "0"
	next, _ := model.submitGoto()
	got := next.(Model)
	if got.status != "invalid PR number" {
		t.Fatalf("status=%q", got.status)
	}
}

func TestOnGotoPRUpsertsAndSelects(t *testing.T) {
	model := New("/tmp")
	model.group = groupPR
	model.entries = []source.Entry{
		{Kind: source.KindPR, Label: "Pull requests (none)", Available: false, Reason: "no open PRs"},
	}
	entry := source.Entry{Kind: source.KindPR, ID: "812", Label: "#812 SharePoint", Available: true}
	next, cmd := model.onGotoPR(gotoPRMsg{entry: entry})
	got := next.(Model)
	if len(got.filteredEntries()) != 1 || got.filteredEntries()[0].ID != "812" {
		t.Fatalf("entries=%v", got.filteredEntries())
	}
	if got.entryIdx != 0 || cmd == nil {
		t.Fatal("expected select+load")
	}
}

func TestGotoPRPromptDigits(t *testing.T) {
	model := New("/tmp")
	model.group = groupPR
	model.focus = focusSources
	next, _ := model.openGoto()
	got := next.(Model)
	next, _ = got.onGotoKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("8")})
	got = next.(Model)
	next, _ = got.onGotoKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	got = next.(Model)
	next, _ = got.onGotoKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
	got = next.(Model)
	if got.gotoInput != "812" {
		t.Fatalf("input=%q", got.gotoInput)
	}
}
