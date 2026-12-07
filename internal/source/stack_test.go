package source

import (
	"path/filepath"
	"testing"
)

func TestBuildStackParentsAndWorktree(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "root.txt", "root\n")
	runGit(t, repo, "add", "root.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "feature-a")
	writeFile(t, repo, "a.txt", "a\n")
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-m", "a")

	runGit(t, repo, "checkout", "-b", "feature-b")
	writeFile(t, repo, "b.txt", "b\n")
	runGit(t, repo, "add", "b.txt")
	runGit(t, repo, "commit", "-m", "b")

	runGit(t, repo, "checkout", "main")
	wt := filepath.Join(t.TempDir(), "wt-a")
	runGit(t, repo, "worktree", "add", wt, "feature-a")

	stack, err := BuildStack(repo)
	if err != nil {
		t.Fatal(err)
	}
	if stack.Root != "main" {
		t.Fatalf("root=%q", stack.Root)
	}
	mainNode := findNode(stack.Nodes, "main")
	if mainNode == nil {
		t.Fatalf("missing root branch in %+v", stack.Nodes)
	}
	if !mainNode.Current {
		t.Fatal("expected main to be current")
	}
	if mainNode.Parent != "" {
		t.Fatalf("main parent=%q want empty", mainNode.Parent)
	}
	if len(stack.Nodes) == 0 || stack.Nodes[0].Branch != "main" {
		t.Fatalf("main should be first top: %+v", stack.Nodes)
	}
	a := findNode(stack.Nodes, "feature-a")
	if a == nil {
		t.Fatalf("missing feature-a in %+v", stack.Nodes)
	}
	if a.Parent != "main" {
		t.Fatalf("feature-a parent=%q", a.Parent)
	}
	if a.WorktreePath == "" {
		t.Fatal("expected worktree on feature-a")
	}
	b := findNode(a.Children, "feature-b")
	if b == nil {
		t.Fatalf("feature-b not under a: %+v", a.Children)
	}
	if b.Parent != "feature-a" {
		t.Fatalf("feature-b parent=%q", b.Parent)
	}
}

func TestBuildStackPRReparents(t *testing.T) {
	nodes := map[string]*StackNode{
		"feature-a": {Branch: "feature-a", Parent: "main"},
		"feature-b": {Branch: "feature-b", Parent: "main"},
	}
	rows := []prRow{{
		Number: 12, Title: "b", HeadRefName: "feature-b", BaseRefName: "feature-a",
	}}
	assignParents("/tmp", nodes, "main", rows, nil)
	if nodes["feature-b"].Parent != "feature-a" {
		t.Fatalf("parent=%q", nodes["feature-b"].Parent)
	}
	orphans := attachPRs([]prRow{{
		Number: 99, Title: "orphan", HeadRefName: "missing", BaseRefName: "feature-a",
	}}, nodes, "main")
	if len(orphans) != 1 || orphans[0].Parent != "feature-a" {
		t.Fatalf("orphan=%+v", orphans)
	}
}

func TestNearestParentSkipsMergedTipsAndSameTip(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "root.txt", "root\n")
	runGit(t, repo, "add", "root.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")

	// Historical tip still present after merge into main.
	runGit(t, repo, "checkout", "-b", "old-feature")
	writeFile(t, repo, "old.txt", "old\n")
	runGit(t, repo, "add", "old.txt")
	runGit(t, repo, "commit", "-m", "old")
	runGit(t, repo, "checkout", "main")
	runGit(t, repo, "merge", "--no-ff", "old-feature", "-m", "merge old")

	// Diverged integration branch that still contains old-feature in history.
	runGit(t, repo, "checkout", "-b", "acceptance")
	writeFile(t, repo, "acc.txt", "acc\n")
	runGit(t, repo, "add", "acc.txt")
	runGit(t, repo, "commit", "-m", "acc")

	// Two feature tips at the same commit.
	runGit(t, repo, "checkout", "main")
	runGit(t, repo, "checkout", "-b", "feature-same-a")
	writeFile(t, repo, "same.txt", "same\n")
	runGit(t, repo, "add", "same.txt")
	runGit(t, repo, "commit", "-m", "same")
	runGit(t, repo, "branch", "feature-same-b")

	stack, err := BuildStack(repo)
	if err != nil {
		t.Fatal(err)
	}
	acc := findNode(stack.Nodes, "acceptance")
	if acc == nil {
		t.Fatal("missing acceptance")
	}
	if acc.Parent != "main" {
		t.Fatalf("acceptance parent=%q, want main (not old-feature)", acc.Parent)
	}
	a := findNode(stack.Nodes, "feature-same-a")
	b := findNode(stack.Nodes, "feature-same-b")
	if a == nil || b == nil {
		t.Fatalf("missing same-tip branches: a=%v b=%v", a, b)
	}
	if a.Parent != "main" || b.Parent != "main" {
		t.Fatalf("same-tip parents a=%q b=%q, want main", a.Parent, b.Parent)
	}
	if findNode(a.Children, "feature-same-b") != nil || findNode(b.Children, "feature-same-a") != nil {
		t.Fatal("same-tip branches must be siblings, not nested")
	}
}

func findNode(nodes []*StackNode, name string) *StackNode {
	for _, n := range nodes {
		if n.Branch == name {
			return n
		}
		if child := findNode(n.Children, name); child != nil {
			return child
		}
	}
	return nil
}
