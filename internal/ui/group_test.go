package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFilterEntriesByGroup(t *testing.T) {
	entries := []source.Entry{
		{Kind: source.KindWorking, Label: "Working tree"},
		{Kind: source.KindStaged, Label: "Staged"},
		{Kind: source.KindStash, Label: "stash@{0}"},
		{Kind: source.KindWorktree, Label: "wt"},
		{Kind: source.KindBranch, Label: "feat"},
		{Kind: source.KindPR, Label: "#1"},
	}
	local := filterEntries(entries, groupLocal)
	if len(local) != 3 {
		t.Fatalf("local=%d", len(local))
	}
	if len(filterEntries(entries, groupWorktree)) != 1 {
		t.Fatal("worktree")
	}
	if len(filterEntries(entries, groupBranch)) != 1 {
		t.Fatal("branch")
	}
	if len(filterEntries(entries, groupPR)) != 1 {
		t.Fatal("pr")
	}
}

func TestGroupFromKey(t *testing.T) {
	group, ok := groupFromKey("f3")
	if !ok || group != groupBranch {
		t.Fatalf("f3 -> %v %v", group, ok)
	}
	if _, ok := groupFromKey("f9"); ok {
		t.Fatal("f9 should be unknown")
	}
}

func TestGroupTitle(t *testing.T) {
	if groupLocal.title() != "Local" {
		t.Fatal(groupLocal.title())
	}
}
