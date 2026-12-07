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
	got, _ = m.onUnifiedKey()
	m = got.(Model)
	if m.unified || len(m.diffDisplay()) != before {
		t.Fatalf("toggle off unified=%v len=%d", m.unified, len(m.diffDisplay()))
	}
}

func TestWhitespaceKeyCyclesAndReloads(t *testing.T) {
	model := expandFixture()
	model.wsPolicy = "trim"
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
