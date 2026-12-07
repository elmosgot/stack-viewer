package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestPRChildRowsIncludesBranchAttached(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{
				{
					Branch: "feature/demo", Parent: "main",
					PR: &source.PRInfo{Number: 5, Title: "Demo", Head: "feature/demo", Base: "main"},
				},
				{
					Branch: "PR #3", Parent: "main", OrphanPR: true,
					PR: &source.PRInfo{Number: 3, Title: "Orphan", Head: "missing", Base: "main"},
				},
			},
		},
		extraPRs: []source.Entry{
			{
				Kind: source.KindPR, ID: "9", Label: "#9 Extra", Available: true,
				PR: &source.PRInfo{Number: 9, Title: "Extra", Head: "feature/extra"},
			},
		},
		expanded:         map[string]bool{prsGroupKey: true},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.prChildRows()
	if len(rows) != 3 {
		t.Fatalf("rows=%v", labels(rows))
	}
	if rows[0].entry.ID != "9" || rows[1].entry.ID != "5" || rows[2].entry.ID != "3" {
		t.Fatalf("order by number desc: %v", labels(rows))
	}
	demo := rows[1]
	if demo.label != "#5 demo" {
		t.Fatalf("want #5 + stripped head, got %q", demo.label)
	}
	orphan := rows[2]
	if orphan.label != "#3 missing" {
		t.Fatalf("orphan label=%q", orphan.label)
	}
	if rows[0].label != "#9 extra" {
		t.Fatalf("extra label=%q", rows[0].label)
	}
}

func TestJumpLinkedBranchToPR(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "feature/demo", Parent: "main",
				PR: &source.PRInfo{Number: 5, Title: "Demo", Head: "feature/demo", Base: "main"},
			}},
		},
		expanded: map[string]bool{
			branchesGroupKey: true,
			prefixGroupKey("branches", prefixFeature): true,
		},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	model.entryIdx = indexOfNodeKey(rows, "feature/demo")
	if model.entryIdx < 0 {
		t.Fatalf("branch missing: %v", labels(rows))
	}
	got, cmd := model.jumpLinked()
	m := got.(Model)
	if !m.expanded[prsGroupKey] {
		t.Fatal("should expand pull requests")
	}
	if m.selectedEntry().Kind != source.KindPR || m.selectedEntry().ID != "5" {
		t.Fatalf("entry=%+v", m.selectedEntry())
	}
	if cmd == nil || !m.loading {
		t.Fatal("expected load")
	}
}

func TestJumpLinkedPRToBranch(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "feature/demo", Parent: "main",
				PR: &source.PRInfo{Number: 5, Title: "Demo", Head: "feature/demo", Base: "main"},
			}},
		},
		expanded:         map[string]bool{prsGroupKey: true},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	for i, row := range rows {
		if row.entry.Kind == source.KindPR && row.entry.ID == "5" {
			model.entryIdx = i
			break
		}
	}
	got, cmd := model.jumpLinked()
	m := got.(Model)
	if !m.expanded[branchesGroupKey] || !m.expanded[prefixGroupKey("branches", prefixFeature)] {
		t.Fatalf("should reveal branch groups: %+v", m.expanded)
	}
	if m.selectedEntry().Kind != source.KindBranch || m.selectedEntry().ID != "feature/demo" {
		t.Fatalf("entry=%+v rows=%v", m.selectedEntry(), labels(m.sourceRows()))
	}
	if cmd == nil || !m.loading {
		t.Fatal("expected load")
	}
}

func TestJumpLinkedPRToRemote(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "PR #7", Parent: "main", OrphanPR: true,
				PR: &source.PRInfo{Number: 7, Title: "Remote only", Head: "feature/remote-only", Base: "main"},
			}},
			Remotes: []source.RemoteGroup{{
				Name: "origin", Base: "origin/main",
				Refs: []source.RemoteRef{{
					Remote: "origin", Name: "feature/remote-only", Ref: "origin/feature/remote-only",
				}},
			}},
		},
		expanded:         map[string]bool{prsGroupKey: true},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	for i, row := range rows {
		if row.entry.Kind == source.KindPR && row.entry.ID == "7" {
			model.entryIdx = i
			break
		}
	}
	got, cmd := model.jumpLinked()
	m := got.(Model)
	if !m.expanded[remoteGroupKey("origin")] ||
		!m.expanded[prefixGroupKey("remote:origin", prefixFeature)] {
		t.Fatalf("should reveal remote groups: %+v", m.expanded)
	}
	if m.selectedEntry().ID != "origin/feature/remote-only" {
		t.Fatalf("entry=%+v", m.selectedEntry())
	}
	if cmd == nil {
		t.Fatal("expected load")
	}
}

func TestJumpLinkedNoLink(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root:  "main",
			Nodes: []*source.StackNode{{Branch: "acceptance", Parent: "main"}},
		},
		expanded:         map[string]bool{branchesGroupKey: true},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	model.entryIdx = indexOfNodeKey(rows, "acceptance")
	got, _ := model.jumpLinked()
	m := got.(Model)
	if m.status != "no linked PR" {
		t.Fatalf("status=%q", m.status)
	}
}
