package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestSourcesPaneKeepsSelectionVisibleWithLongPRBadges(t *testing.T) {
	nodes := make([]*source.StackNode, 0, 30)
	for i := 1; i <= 30; i++ {
		nodes = append(nodes, &source.StackNode{
			Branch:   fmt.Sprintf("feature/very-long-branch-name-%d", i),
			OrphanPR: true,
			PR: &source.PRInfo{
				Number: i,
				Title:  fmt.Sprintf("Title for pull request number %d", i),
				Head:   fmt.Sprintf("feature/very-long-branch-name-%d", i),
				Draft:  false, Review: "approved", CI: "pass",
			},
		})
	}
	model := Model{
		width: 80, height: 24, focus: focusSources, leftWidth: 30,
		stackLoaded: true,
		stack:       source.Stack{Root: "main", Nodes: nodes},
		expanded: map[string]bool{
			localGroupKey: true, branchesGroupKey: true, prsGroupKey: true,
		},
		commitSelections: map[string]source.Entry{},
	}
	rows := model.sourceRows()
	last := -1
	for i, r := range rows {
		if r.entry.Kind == source.KindPR {
			last = i
		}
	}
	if last < 0 {
		t.Fatal("no PR rows")
	}
	model.entryIdx = last
	model.syncEntryScroll()

	sourcesH, _ := model.leftSplitHeights()
	leftW, _ := model.paneWidths()
	pane := model.renderSources(leftW, sourcesH)
	if got := lipgloss.Height(pane); got > sourcesH {
		t.Fatalf("sources pane height %d exceeds budget %d (wrapping?)", got, sourcesH)
	}
	visible := paneListRows(sourcesH)
	if model.entryIdx < model.entryScroll || model.entryIdx >= model.entryScroll+visible {
		t.Fatalf("cursor not in scroll window: idx=%d scroll=%d visible=%d",
			model.entryIdx, model.entryScroll, visible)
	}
	// Selected PR label fragment should appear in the rendered pane.
	want := fmt.Sprintf("#%d", rows[last].entry.PR.Number)
	if !strings.Contains(pane, want) {
		t.Fatalf("selected PR %s not visible in pane (scroll=%d idx=%d)",
			want, model.entryScroll, model.entryIdx)
	}
}
