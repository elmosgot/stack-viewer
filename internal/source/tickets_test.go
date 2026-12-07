package source

import "testing"

func TestBranchTicketsAndStoryTicket(t *testing.T) {
	cases := []struct {
		branch string
		want   []string
		story  string
	}{
		{
			branch: "feature/BADM-3058-BADM-4031-support-put-method",
			want:   []string{"BADM-3058", "BADM-4031"},
			story:  "BADM-3058",
		},
		{
			branch: "feature/BADM-3058-3-document-tonen-aanpassen-part-2",
			want:   []string{"BADM-3058"},
			story:  "",
		},
		{
			branch: "refs/heads/feature/ABC-1-ABC-2-x",
			want:   []string{"ABC-1", "ABC-2"},
			story:  "ABC-1",
		},
		{branch: "main", want: nil, story: ""},
	}
	for _, tc := range cases {
		got := branchTickets(tc.branch)
		if len(got) != len(tc.want) {
			t.Fatalf("%s tickets=%v want %v", tc.branch, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%s tickets=%v want %v", tc.branch, got, tc.want)
			}
		}
		if storyTicket(tc.branch) != tc.story {
			t.Fatalf("%s story=%q want %q", tc.branch, storyTicket(tc.branch), tc.story)
		}
	}
}

func TestAssignParentsStoryOverridesPRBaseMain(t *testing.T) {
	story := "feature/BADM-3058-3-document-tonen-aanpassen-part-2"
	sub := "feature/BADM-3058-BADM-4031-support-put-method"
	sib := "feature/BADM-3058-BADM-4032-easyadmin-metadata-edit"
	nodes := map[string]*StackNode{
		story:                  {Branch: story},
		sub:                    {Branch: sub},
		sib:                    {Branch: sib},
		"feature/OTHER-1-solo": {Branch: "feature/OTHER-1-solo"},
	}
	rows := []prRow{
		{Number: 1, HeadRefName: sub, BaseRefName: "main"},
		{Number: 2, HeadRefName: sib, BaseRefName: "main"},
	}
	assignParents("/tmp", nodes, "main", rows, map[string]bool{})
	if nodes[sub].Parent != story {
		t.Fatalf("sub parent=%q want %q", nodes[sub].Parent, story)
	}
	if nodes[sib].Parent != story {
		t.Fatalf("sib parent=%q want %q", nodes[sib].Parent, story)
	}
	if nodes[story].Parent != "main" && nodes[story].Parent != "" {
		// nearestParent may return main; story has one ticket so no story override
		if nodes[story].Parent != "main" {
			t.Fatalf("story parent=%q", nodes[story].Parent)
		}
	}
}

func TestResolveStoryParentNearest(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "root.txt", "root\n")
	runGit(t, repo, "add", "root.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "feature/STORY-1-older")
	writeFile(t, repo, "old.txt", "old\n")
	runGit(t, repo, "add", "old.txt")
	runGit(t, repo, "commit", "-m", "older story tip")

	runGit(t, repo, "checkout", "-b", "feature/STORY-1-newer")
	writeFile(t, repo, "new.txt", "new\n")
	runGit(t, repo, "add", "new.txt")
	runGit(t, repo, "commit", "-m", "newer story tip")

	runGit(t, repo, "checkout", "-b", "feature/STORY-1-STORY-2-sub")
	writeFile(t, repo, "sub.txt", "sub\n")
	runGit(t, repo, "add", "sub.txt")
	runGit(t, repo, "commit", "-m", "subtask")

	nodes := map[string]*StackNode{
		"feature/STORY-1-older":       {Branch: "feature/STORY-1-older"},
		"feature/STORY-1-newer":       {Branch: "feature/STORY-1-newer"},
		"feature/STORY-1-STORY-2-sub": {Branch: "feature/STORY-1-STORY-2-sub"},
	}
	got := resolveStoryParent(repo, "feature/STORY-1-STORY-2-sub", nodes)
	if got != "feature/STORY-1-newer" {
		t.Fatalf("parent=%q want newer story tip", got)
	}
}

func TestWorktreeBaseForNode(t *testing.T) {
	node := &StackNode{Branch: "feature/X", Parent: "feature/STORY-1"}
	if got := WorktreeBaseForNode(node, "main"); got != "feature/STORY-1" {
		t.Fatalf("got %q", got)
	}
	node.Parent = "main"
	if got := WorktreeBaseForNode(node, "main"); got != "" {
		t.Fatalf("root parent should yield empty, got %q", got)
	}
}
