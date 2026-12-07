package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestPRFlagsDraftReady(t *testing.T) {
	draft := prFlags(&source.PRInfo{Draft: true})
	if !badgesHas(draft, "D") || badgesHas(draft, "R") {
		t.Fatalf("draft=%v", badgesText(draft))
	}
	ready := prFlags(&source.PRInfo{Draft: false})
	if !badgesHas(ready, "R") || badgesHas(ready, "D") {
		t.Fatalf("ready=%v", badgesText(ready))
	}
}

func TestPRFlagsReviewCICIConflict(t *testing.T) {
	flags := prFlags(&source.PRInfo{
		Draft: false, Review: "approved", CI: "fail", Conflict: true,
	})
	text := badgesText(flags)
	for _, want := range []string{"R", "A", "✗", "X"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	flags = prFlags(&source.PRInfo{Review: "changes", CI: "pending"})
	if !badgesHas(flags, "C") || !badgesHas(flags, "…") {
		t.Fatalf("%q", badgesText(flags))
	}
}

func TestBranchFlagsMergedGoneStale(t *testing.T) {
	node := &source.StackNode{
		Branch: "feature/x", Merged: true, UpstreamGone: true,
		LastCommit: time.Now().Add(-40 * 24 * time.Hour),
		Dirty:      true, Ahead: 2, Behind: 1,
	}
	flags := branchFlags(node)
	text := badgesText(flags)
	for _, want := range []string{"M", "G", "↑2", "↓1", "S", "W"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	local := branchFlags(&source.StackNode{Branch: "local"})
	if !badgesHas(local, "L") {
		t.Fatalf("expected L: %q", badgesText(local))
	}
}

func TestNodeBadgesIncludesIdentityAndFlags(t *testing.T) {
	node := &source.StackNode{
		Branch: "feature/x", Current: true, WorktreePath: "/tmp/wt",
		PR:     &source.PRInfo{Number: 12, Draft: true, CI: "pass"},
		Merged: true,
	}
	bs := nodeBadges(node)
	text := badgesText(bs)
	for _, want := range []string{"wt", "#12", "D", "✓", "*", "M"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
}

func TestSourceListLineKeepsWidthWithBadges(t *testing.T) {
	bs := []badge{
		{text: "M", color: badgeGreen},
		{text: "↑2", color: badgeYellow},
	}
	line := sourceListLine(rowFocused, "feature/very-long-branch-name-here", bs, 24)
	if lipgloss.Width(line) > 24 {
		t.Fatalf("width=%d line=%q", lipgloss.Width(line), line)
	}
	if !strings.Contains(line, "M") || !strings.Contains(line, "↑2") {
		t.Fatalf("missing badges: %q", line)
	}
}

func TestSourceListLineFitsLongHeadBadge(t *testing.T) {
	bs := []badge{
		{text: "R", color: badgeGreen},
		{text: "A", color: badgeGreen},
		{text: "⎇ feature/very-long-branch-name-that-overflows", color: badgeMuted},
	}
	for _, width := range []int{20, 28, 36} {
		line := sourceListLine(rowFocused, "#42 fix the thing", bs, width)
		if got := lipgloss.Width(line); got > width {
			t.Fatalf("width=%d got=%d line=%q", width, got, line)
		}
	}
}

func TestFitBadgesTruncatesTrailing(t *testing.T) {
	bs := []badge{
		{text: "R", color: badgeGreen},
		{text: "⎇ feature/long-name", color: badgeMuted},
	}
	got := fitBadges(bs, 12)
	if badgesWidth(got) > 12 {
		t.Fatalf("still too wide: %q width=%d", badgesText(got), badgesWidth(got))
	}
	if len(got) == 0 || got[0].text != "R" {
		t.Fatalf("expected to keep short flags first: %+v", got)
	}
}

func TestSourceFilterMatchesBadgeText(t *testing.T) {
	model := Model{
		stack: source.Stack{
			Root: "main",
			Nodes: []*source.StackNode{{
				Branch: "acceptance", Parent: "main", Merged: true,
			}},
		},
		expanded:         map[string]bool{branchesGroupKey: true},
		commitSelections: map[string]source.Entry{},
		sourceFilter:     "M",
	}
	rows := model.sourceRows()
	if !hasLabel(rows, "acceptance") {
		t.Fatalf("filter should match merged badge: %v", labels(rows))
	}
}
