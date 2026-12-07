package source

import (
	"strings"
	"testing"
)

func TestListCommitsAndCumulative(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "f.txt", "base\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "base")
	runGit(t, repo, "branch", "-M", "main")
	runGit(t, repo, "checkout", "-b", "tip")

	writeFile(t, repo, "f.txt", "base\nc1\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "c1")
	c1 := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	writeFile(t, repo, "g.txt", "only-c2\n")
	runGit(t, repo, "add", "g.txt")
	runGit(t, repo, "commit", "-m", "c2")

	writeFile(t, repo, "h.txt", "only-c3\n")
	runGit(t, repo, "add", "h.txt")
	runGit(t, repo, "commit", "-m", "c3")
	c3 := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	commits, err := ListCommits(repo, "main", "tip", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 3 {
		t.Fatalf("commits=%d", len(commits))
	}

	rootCommits, err := ListCommits(repo, "main", "main", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rootCommits) == 0 {
		t.Fatal("base==tip should list tip history, not empty range")
	}

	entry := CommitsEntry([]string{c1, c3})
	files, err := ListFiles(repo, entry)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, f := range files {
		paths[f.Path] = true
	}
	if !paths["f.txt"] || !paths["h.txt"] {
		t.Fatalf("files=%+v", files)
	}
	if paths["g.txt"] {
		t.Fatal("c2 file should not appear when c2 skipped/not selected")
	}
	bodies, err := LoadBodies(repo, entry, FileInfo{Path: "h.txt", Status: StatusAdd})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bodies.After, "only-c3") {
		t.Fatalf("after=%q", bodies.After)
	}
}

func TestCumulativeSkipsConflict(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "f.txt", "line\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "base")

	writeFile(t, repo, "f.txt", "alpha\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "a")
	a := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	runGit(t, repo, "checkout", "-B", "other", "HEAD~1")
	writeFile(t, repo, "f.txt", "beta\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "b")
	b := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	entry := CommitsEntry([]string{a, b})
	_, err := ListFiles(repo, entry)
	if err != nil {
		t.Fatal(err)
	}
	conflicts := CommitConflicts(repo, entry.ID)
	if len(conflicts) == 0 {
		t.Fatal("expected a conflict skip")
	}
}

func runGitOut(t *testing.T, repo string, args ...string) string {
	t.Helper()
	out, err := gitOutput(repo, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
