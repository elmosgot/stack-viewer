package source

import (
	"path/filepath"
	"testing"
)

func TestListRemoteGroupsFromCheckout(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "a.txt", "a\n")
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")

	bare := filepath.Join(t.TempDir(), "bare.git")
	runGit(t, repo, "clone", "--bare", repo, bare)
	runGit(t, repo, "remote", "add", "origin", bare)
	runGit(t, repo, "fetch", "origin")
	runGit(t, repo, "branch", "feature/demo")
	runGit(t, repo, "push", "origin", "feature/demo")

	groups := listRemoteGroups(repo, "main")
	if len(groups) != 1 || groups[0].Name != "origin" {
		t.Fatalf("groups=%+v", groups)
	}
	if groups[0].Base != "origin/main" {
		t.Fatalf("base=%q", groups[0].Base)
	}
	names := map[string]bool{}
	for _, ref := range groups[0].Refs {
		names[ref.Name] = true
		if ref.Remote != "origin" || ref.Ref != "origin/"+ref.Name {
			t.Fatalf("ref=%+v", ref)
		}
	}
	if !names["main"] || !names["feature/demo"] {
		t.Fatalf("names=%v", names)
	}
}

func TestSplitRemoteRef(t *testing.T) {
	remote, name, ok := splitRemoteRef("origin/feature/x")
	if !ok || remote != "origin" || name != "feature/x" {
		t.Fatalf("%s %s %v", remote, name, ok)
	}
	if _, _, ok := splitRemoteRef("origin"); ok {
		t.Fatal("bare remote name should be skipped")
	}
	if _, _, ok := splitRemoteRef("origin/HEAD"); ok {
		t.Fatal("HEAD should be skipped")
	}
}

func TestBuildStackIncludesRemotes(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "a.txt", "a\n")
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")
	bare := filepath.Join(t.TempDir(), "bare.git")
	runGit(t, repo, "clone", "--bare", repo, bare)
	runGit(t, repo, "remote", "add", "origin", bare)
	runGit(t, repo, "fetch", "origin")

	stack, err := BuildStack(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(stack.Remotes) != 1 || stack.Remotes[0].Name != "origin" {
		t.Fatalf("remotes=%+v", stack.Remotes)
	}
}
