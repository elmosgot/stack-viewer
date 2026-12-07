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

func TestViewModeKeyCycles(t *testing.T) {
	model := expandFixture()
	model.expandUnchanged = true
	model.height = 12
	model.diffScroll = 3
	splitLen := len(model.diffDisplay())

	got, _ := model.onUnifiedKey()
	m := got.(Model)
	if m.viewMode != viewUnified {
		t.Fatalf("mode=%v want unified", m.viewMode)
	}
	unifiedLen := len(m.diffDisplay())
	if unifiedLen <= splitLen {
		t.Fatalf("unified display=%d split=%d", unifiedLen, splitLen)
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll reset to %d", m.diffScroll)
	}

	got, _ = m.onUnifiedKey()
	m = got.(Model)
	if m.viewMode != viewInline {
		t.Fatalf("mode=%v want inline", m.viewMode)
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll after inline=%d", m.diffScroll)
	}

	got, _ = m.onUnifiedKey()
	m = got.(Model)
	if m.viewMode != viewSplit || len(m.diffDisplay()) != splitLen {
		t.Fatalf("mode=%v len=%d want split len=%d", m.viewMode, len(m.diffDisplay()), splitLen)
	}
	if m.diffScroll != 3 {
		t.Fatalf("scroll after split=%d", m.diffScroll)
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
	model.viewMode = viewUnified
	model.wsPolicy = "ignore"
	got := model.diffModeMarker()
	if !strings.Contains(got, "unified") || !strings.Contains(got, "ws:ignore") {
		t.Fatalf("marker=%q", got)
	}
	model.viewMode = viewInline
	got = model.diffModeMarker()
	if !strings.Contains(got, "inline") {
		t.Fatalf("inline marker=%q", got)
	}
}

func TestSingleColumnViewModes(t *testing.T) {
	model := expandFixture()
	model.files = []source.FileInfo{{Path: "a.go", Status: source.StatusModify}}
	if model.singleColumnDiff() {
		t.Fatal("split should not force single column for modify")
	}
	model.viewMode = viewUnified
	if !model.singleColumnDiff() {
		t.Fatal("unified should act as single column")
	}
	model.viewMode = viewInline
	if !model.singleColumnDiff() {
		t.Fatal("inline should act as single column")
	}
}
