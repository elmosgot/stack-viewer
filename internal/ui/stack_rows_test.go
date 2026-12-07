package ui

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func defaultSectionExpanded() map[string]bool {
	return map[string]bool{
		localGroupKey:    true,
		branchesGroupKey: true,
	}
}

func TestSourceRowsFlattenAndExpand(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Local: []source.Entry{
				{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
			},
			Nodes: []*source.StackNode{{
				Branch: "feature-a", Parent: "main",
				Children: []*source.StackNode{{Branch: "feature-b", Parent: "feature-a"}},
			}},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	if !hasLabel(rows, "feature-a") || !hasLabel(rows, "feature-b") {
		t.Fatalf("rows=%v", labels(rows))
	}
	model.expanded["feature-a"] = true
	rows = model.sourceRows()
	if !hasLabel(rows, "vs parent") || !hasLabel(rows, "commits…") {
		t.Fatalf("expanded rows=%v", labels(rows))
	}
}

func TestSourceRowsShowsRootBranch(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{
				{Branch: "main", Parent: "", Current: true},
			},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	mainRow := rowByLabel(rows, "main")
	if mainRow.nodeKey != "main" || !mainRow.selectable {
		t.Fatalf("main row=%+v labels=%v", mainRow, labels(rows))
	}
	if !badgesHas(mainRow.badges, "*") {
		t.Fatalf("expected current badge: %q", badgesText(mainRow.badges))
	}
	model.expanded["main"] = true
	rows = model.sourceRows()
	if !hasLabel(rows, "commits…") {
		t.Fatalf("root expand should offer commits: %v", labels(rows))
	}
	if hasLabel(rows, "vs parent") {
		t.Fatal("root should not offer vs parent")
	}
}

func TestSourceFilterKeepsAncestors(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{
				{Branch: "feature/keep-me", Parent: "main"},
				{Branch: "feature/other", Parent: "main"},
				{Branch: "acceptance", Parent: "main"},
			},
		},
		expanded:         map[string]bool{},
		commitSelections: map[string]source.Entry{},
		sourceFilter:     "keep-me",
	}
	rows := model.sourceRows()
	if !hasLabel(rows, "keep-me") || !hasLabel(rows, "feature/") {
		t.Fatalf("rows=%v", labels(rows))
	}
	if hasLabel(rows, "other") || hasLabel(rows, "acceptance") {
		t.Fatalf("filter leaked non-matches: %v", labels(rows))
	}
	if !hasLabel(rows, branchesGroupLabel) {
		t.Fatalf("filter should keep branches section: %v", labels(rows))
	}
}

func TestNextSelectableSkipsHeaders(t *testing.T) {
	model := findListFixture()
	rows := model.sourceRows()
	start := firstSelectableRow(rows)
	next := nextSelectableRow(rows, start, 1)
	if next <= start {
		t.Fatalf("start=%d next=%d", start, next)
	}
	if !rows[next].selectable {
		t.Fatal("landed on header")
	}
}

func TestSourceRowsTopSections(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Local: []source.Entry{
				{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
			},
			Nodes: []*source.StackNode{
				{Branch: "acceptance", Parent: "main"},
				{
					Branch: "feature/demo", Parent: "main", WorktreePath: "/tmp/wt-demo",
				},
				{
					Branch: "orphan-wt", Parent: "main", WorktreePath: "/tmp/orphan", OrphanWT: true,
				},
				{
					Branch: "PR #7", Parent: "main", OrphanPR: true,
					PR: &source.PRInfo{Number: 7, Title: "Thing", Head: "x", Base: "main"},
				},
			},
			Remotes: []source.RemoteGroup{{
				Name: "origin", Base: "origin/main",
				Refs: []source.RemoteRef{
					{Remote: "origin", Name: "main", Ref: "origin/main"},
					{Remote: "origin", Name: "feature/remote-demo", Ref: "origin/feature/remote-demo"},
				},
			}},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	for _, label := range []string{localGroupLabel, branchesGroupLabel, "origin", worktreesGroupLabel, prsGroupLabel} {
		if !hasLabel(rows, label) {
			t.Fatalf("missing section %q in %v", label, labels(rows))
		}
		hdr := rowByLabel(rows, label)
		if !hdr.selectable || !hdr.expandable || hdr.indent != 0 {
			t.Fatalf("section %q not selectable/expandable: %+v", label, hdr)
		}
	}
	if !hasLabel(rows, "Working tree") || !hasLabel(rows, "acceptance") {
		t.Fatalf("expanded local/branches missing children: %v", labels(rows))
	}
	if !hasLabel(rows, "feature/") {
		t.Fatalf("path folder under branches missing: %v", labels(rows))
	}
	if hasLabel(rows, "demo") {
		t.Fatalf("path folders should start collapsed: %v", labels(rows))
	}
	if rowByLabel(rows, "Working tree").indent != 1 || rowByLabel(rows, "acceptance").indent != 1 {
		t.Fatalf("section children should be indent 1: %v", labels(rows))
	}
	if hasLabel(rows, "orphan-wt") || hasLabel(rows, "#7 x") || hasLabel(rows, "remote-demo") {
		t.Fatalf("collapsed sections leaked children: %v", labels(rows))
	}
	if hasLabel(rows, "orphan-wt") {
		t.Fatal("orphan worktree must not appear under branches")
	}

	model.expanded[pathGroupKey("branches", "feature")] = true
	model.expanded[worktreesGroupKey] = true
	model.expanded[prsGroupKey] = true
	model.expanded[remoteGroupKey("origin")] = true
	model.expanded[pathGroupKey("remote:origin", "feature")] = true
	rows = model.sourceRows()
	if !hasLabel(rows, "demo") {
		t.Fatalf("expanded path folder missing demo: %v", labels(rows))
	}
	if !hasLabel(rows, "orphan-wt") || !hasLabel(rows, "feature/demo") {
		t.Fatalf("worktrees children: %v", labels(rows))
	}
	if !hasLabel(rows, "#7 x") {
		t.Fatalf("PR children: %v", labels(rows))
	}
	if !hasLabel(rows, "main") || !hasLabel(rows, "feature/") || !hasLabel(rows, "remote-demo") {
		t.Fatalf("origin children: %v", labels(rows))
	}
	originIdx := indexOfLabel(rows, "origin")
	branchesIdx := indexOfLabel(rows, branchesGroupLabel)
	worktreesIdx := indexOfLabel(rows, worktreesGroupLabel)
	if branchesIdx >= originIdx || originIdx >= worktreesIdx {
		t.Fatalf("section order branches=%d origin=%d worktrees=%d", branchesIdx, originIdx, worktreesIdx)
	}
}

func TestSourceRowsPathGroups(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{
				{Branch: "acceptance", Parent: "main"},
				{
					Branch: "feature/BADM-3058-base", Parent: "main",
					Children: []*source.StackNode{{
						Branch: "feature/BADM-4031-child", Parent: "feature/BADM-3058-base",
					}},
				},
				{Branch: "zooid/abc/s1", Parent: "main"},
			},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	if !hasLabel(rows, "acceptance") {
		t.Fatalf("ungrouped missing: %v", labels(rows))
	}
	if !hasLabel(rows, "feature/") || !hasLabel(rows, "zooid/abc/") {
		t.Fatalf("path headers missing: %v", labels(rows))
	}
	featHdr := rowByLabel(rows, "feature/")
	if !featHdr.selectable || !featHdr.expandable || featHdr.nodeKey != pathGroupKey("branches", "feature") {
		t.Fatalf("path header should be expandable: %+v", featHdr)
	}
	if hasLabel(rows, "BADM-3058-base") || hasLabel(rows, "s1") {
		t.Fatalf("path folders should start collapsed: %v", labels(rows))
	}

	model.expanded[pathGroupKey("branches", "feature")] = true
	model.expanded[pathGroupKey("branches", "zooid/abc")] = true
	rows = model.sourceRows()
	if !hasLabel(rows, "BADM-3058-base") || !hasLabel(rows, "BADM-4031-child") {
		t.Fatalf("basename leaves missing: %v", labels(rows))
	}
	if !hasLabel(rows, "s1") {
		t.Fatalf("nested basename missing: %v", labels(rows))
	}
	if hasLabel(rows, "feature/BADM-3058-base") || hasLabel(rows, "zooid/abc/s1") {
		t.Fatalf("full path labels should be stripped: %v", labels(rows))
	}

	acc := rowByLabel(rows, "acceptance")
	feat := rowByLabel(rows, "BADM-3058-base")
	child := rowByLabel(rows, "BADM-4031-child")
	featHdr = rowByLabel(rows, "feature/")
	if acc.indent != 1 || featHdr.indent != 1 {
		t.Fatalf("under-section depth: acc=%d featHdr=%d", acc.indent, featHdr.indent)
	}
	if feat.indent != 2 || child.indent != 2 {
		t.Fatalf("leaves under feature/ should be siblings: feat=%d child=%d", feat.indent, child.indent)
	}
	if feat.nodeKey != "feature/BADM-3058-base" || child.nodeKey != "feature/BADM-4031-child" {
		t.Fatalf("nodeKeys=%q %q", feat.nodeKey, child.nodeKey)
	}
	if indexOfLabel(rows, "acceptance") > indexOfLabel(rows, "feature/") {
		t.Fatal("ungrouped should precede feature/ group")
	}
	if indexOfLabel(rows, "feature/") > indexOfLabel(rows, "zooid/abc/") {
		t.Fatal("feature/ should precede zooid/abc/")
	}
}

func TestSourceRowsPathGroupsFlatUnderSharedPrefix(t *testing.T) {
	story := "feature/BADM-3058-3-document"
	sub := "feature/BADM-3058-BADM-4031-support-put-method"
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "acceptance", Parent: "main",
				Children: []*source.StackNode{{
					Branch: story, Parent: "acceptance",
					Children: []*source.StackNode{{
						Branch: sub, Parent: story,
					}},
				}},
			}},
		},
		expanded: map[string]bool{
			localGroupKey:                       true,
			branchesGroupKey:                    true,
			pathGroupKey("branches", "feature"): true,
		},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	if !hasLabel(rows, "acceptance") {
		t.Fatalf("acceptance missing: %v", labels(rows))
	}
	storyRow := rowByLabel(rows, "BADM-3058-3-document")
	subRow := rowByLabel(rows, "BADM-3058-BADM-4031-support-put-method")
	if storyRow.nodeKey != story || subRow.nodeKey != sub {
		t.Fatalf("missing path-grouped story rows: %v", labels(rows))
	}
	if storyRow.indent != 2 || subRow.indent != 2 {
		t.Fatalf("story indent=%d sub indent=%d want both 2", storyRow.indent, subRow.indent)
	}
	if indexOfLabel(rows, "BADM-3058-3-document") < indexOfLabel(rows, "feature/") {
		t.Fatal("story should sit under the feature/ header")
	}
	seen := 0
	for _, row := range rows {
		if row.nodeKey == story {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("story rendered %d times", seen)
	}
}

func TestPathFolderToggleExpand(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{
				{Branch: "feature/demo", Parent: "main"},
			},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	model.entryIdx = indexOfLabel(rows, "feature/")
	if model.entryIdx < 0 {
		t.Fatalf("feature/ missing: %v", labels(rows))
	}
	next, _ := model.toggleExpand()
	got := next.(Model)
	if !got.expanded[pathGroupKey("branches", "feature")] {
		t.Fatal("feature/ should expand")
	}
	rows = got.sourceRows()
	if !hasLabel(rows, "demo") {
		t.Fatalf("expanded folder missing leaf: %v", labels(rows))
	}
}

func TestPRGroupCollapsedByDefault(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "PR #12", Parent: "main", OrphanPR: true,
				PR: &source.PRInfo{Number: 12, Title: "Add thing", Head: "x", Base: "main"},
			}},
		},
		extraPRs: []source.Entry{
			{Kind: source.KindPR, ID: "99", Label: "#99 Extra", Available: true},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	if !hasLabel(rows, prsGroupLabel) {
		t.Fatalf("missing PRs header: %v", labels(rows))
	}
	if hasLabel(rows, "#12 x") || hasLabel(rows, "#99 Extra") {
		t.Fatalf("PRs should be collapsed: %v", labels(rows))
	}
	hdr := rowByLabel(rows, prsGroupLabel)
	if !hdr.expandable || hdr.nodeKey != prsGroupKey || hdr.indent != 0 {
		t.Fatalf("header=%+v", hdr)
	}
	if hasLabel(rows, "PR #12") {
		t.Fatal("orphan PR must not appear in branch list")
	}

	model.expanded[prsGroupKey] = true
	rows = model.sourceRows()
	if !hasLabel(rows, "#12 x") || !hasLabel(rows, "#99 Extra") {
		t.Fatalf("expanded PRs missing: %v", labels(rows))
	}
}

func TestPRGroupShowsChildrenWhenFiltering(t *testing.T) {
	model := Model{
		stack: source.Stack{Root: "main"},
		extraPRs: []source.Entry{
			{Kind: source.KindPR, ID: "99", Label: "#99 Extra", Available: true},
		},
		expanded:         map[string]bool{},
		commitSelections: map[string]source.Entry{},
		sourceFilter:     "Extra",
	}
	rows := model.sourceRows()
	if !hasLabel(rows, prsGroupLabel) || !hasLabel(rows, "#99 Extra") {
		t.Fatalf("filter should reveal PR: %v", labels(rows))
	}
}

func TestPRListLabelKeepsNumberAndBranchPrefix(t *testing.T) {
	if got := prListLabel(42, "feature/zooid-123-long-suffix", "ignored title"); got != "#42 zooid-123-long-suffix" {
		t.Fatalf("got %q", got)
	}
	line := sourceListLine(rowFocused, prListLabel(42, "feature/ab-9-rest-of-name", "title"), prFlags(&source.PRInfo{
		Draft: false, Review: "approved", CI: "pass",
	}), 22)
	if !strings.Contains(line, "#42") {
		t.Fatalf("PR number missing: %q", line)
	}
	if !strings.Contains(line, "ab-9") {
		t.Fatalf("branch project prefix missing: %q", line)
	}
}

func TestSectionToggleExpand(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusSources,
		stack: source.Stack{
			Root: "main",
			Local: []source.Entry{
				{Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true},
			},
		},
		expanded:         defaultSectionExpanded(),
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	model.entryIdx = indexOfLabel(rows, localGroupLabel)
	next, _ := model.toggleExpand()
	got := next.(Model)
	if got.expanded[localGroupKey] {
		t.Fatal("local should collapse")
	}
	rows = got.sourceRows()
	if hasLabel(rows, "Working tree") {
		t.Fatalf("collapsed local still shows children: %v", labels(rows))
	}
}

func labels(rows []sourceRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.label
	}
	return out
}

func hasLabel(rows []sourceRow, want string) bool {
	for _, r := range rows {
		if r.label == want {
			return true
		}
	}
	return false
}

func rowByLabel(rows []sourceRow, want string) sourceRow {
	for _, r := range rows {
		if r.label == want {
			return r
		}
	}
	return sourceRow{}
}

func indexOfLabel(rows []sourceRow, want string) int {
	for i, r := range rows {
		if r.label == want {
			return i
		}
	}
	return -1
}
