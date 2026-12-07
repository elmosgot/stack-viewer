package ui

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestWhitespacePolicyCycles(t *testing.T) {
	if got := nextWhitespacePolicy("trim"); got != "ignore" {
		t.Fatalf("got %q", got)
	}
	if got := nextWhitespacePolicy("ignore"); got != "default" {
		t.Fatalf("got %q", got)
	}
	if got := nextWhitespacePolicy("default"); got != "trim" {
		t.Fatalf("got %q", got)
	}
}

func TestUnifiedKeyExpandsDisplay(t *testing.T) {
	model := expandFixture()
	model.expandUnchanged = true
	model.height = 12
	model.diffScroll = 3
	before := len(model.diffDisplay())
	got, _ := model.onUnifiedKey()
	m := got.(Model)
	if !m.unified {
		t.Fatal("expected unified")
	}
	after := len(m.diffDisplay())
	if after <= before {
		t.Fatalf("unified display=%d collapsed=%d", after, before)
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll reset to %d", m.diffScroll)
	}
	got, _ = m.onUnifiedKey()
	m = got.(Model)
	if m.unified || len(m.diffDisplay()) != before {
		t.Fatalf("toggle off unified=%v len=%d", m.unified, len(m.diffDisplay()))
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll after toggle back=%d", m.diffScroll)
	}
}

func TestWhitespaceKeyCyclesAndReloads(t *testing.T) {
	model := expandFixture()
	model.wsPolicy = "trim"
	model.diffScroll = 4
	model.forceOpen = true
	model.expanded = map[string]bool{localGroupKey: true, branchesGroupKey: true}
	model.stack = source.Stack{Local: []source.Entry{{
		Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
	}}}
	model.entryIdx = 1 // Working tree under local\
	got, cmd := model.onWhitespaceKey()
	m := got.(Model)
	if m.wsPolicy != "ignore" {
		t.Fatalf("policy=%q", m.wsPolicy)
	}
	if !m.loading || cmd == nil {
		t.Fatal("expected reload cmd")
	}
	if m.status != "ws:ignore" {
		t.Fatalf("status=%q", m.status)
	}
	if !m.preserveDiffView {
		t.Fatal("expected preserveDiffView")
	}
	if !m.forceOpen {
		t.Fatal("forceOpen cleared on w")
	}
	if m.diffScroll != 4 {
		t.Fatalf("scroll reset to %d", m.diffScroll)
	}
}

func TestWhitespaceReloadPreservesScrollAndForceOpen(t *testing.T) {
	model := expandFixture()
	model.expandUnchanged = true
	model.height = 12
	model.wsPolicy = "trim"
	model.diffScroll = 3
	model.diffColOffset = 8
	model.forceOpen = true
	model.preserveDiffView = true
	model.diffSeq = 7
	rows := model.diffRows
	next, _ := model.onDiff(diffMsg{seq: 7, rows: rows})
	m := next.(Model)
	if !m.forceOpen {
		t.Fatal("forceOpen should stay sticky")
	}
	if m.preserveDiffView {
		t.Fatal("preserve flag should clear")
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll=%d want 3", m.diffScroll)
	}
	if m.diffColOffset != 8 {
		t.Fatalf("colOffset=%d want 8", m.diffColOffset)
	}
	// Non-preserve path would re-land near the first change block (often scroll 0).
	if m.diffLanding != landTop {
		t.Fatalf("landing=%v", m.diffLanding)
	}
}

func TestDiffModeMarker(t *testing.T) {
	model := Model{wsPolicy: "trim"}
	if model.diffModeMarker() != "" {
		t.Fatalf("default marker=%q", model.diffModeMarker())
	}
	model.unified = true
	model.wsPolicy = "ignore"
	got := model.diffModeMarker()
	if !strings.Contains(got, "unified") || !strings.Contains(got, "ws:ignore") {
		t.Fatalf("marker=%q", got)
	}
}

func TestUnifiedDisablesSideScroll(t *testing.T) {
	model := expandFixture()
	model.unified = true
	model.files = []source.FileInfo{{Path: "a.go", Status: source.StatusModify}}
	if !model.singleColumnDiff() {
		t.Fatal("unified should act as single column")
	}
}
