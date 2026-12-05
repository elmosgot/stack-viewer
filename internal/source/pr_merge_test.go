package source

import (
	"strings"
	"testing"
)

func TestResolveMergedPREndsTwoParents(t *testing.T) {
	repo := initMergeRepo(t, true)
	merge := gitRev(t, repo, "HEAD")
	payload := prViewPayload{
		HeadRefOid:  gitRev(t, repo, "HEAD^2"),
		MergeCommit: &prMergeCommit{Oid: merge},
	}
	base, head, ok := resolveMergedPREnds(repo, payload)
	if !ok {
		t.Fatal("expected merge ends")
	}
	wantBase := gitRev(t, repo, "HEAD^1")
	wantHead := gitRev(t, repo, "HEAD^2")
	if base != wantBase || head != wantHead {
		t.Fatalf("base=%s head=%s want %s %s", base, head, wantBase, wantHead)
	}
}

func TestResolveMergedPREndsSquash(t *testing.T) {
	repo := initMergeRepo(t, false)
	merge := gitRev(t, repo, "HEAD")
	payload := prViewPayload{MergeCommit: &prMergeCommit{Oid: merge}}
	base, head, ok := resolveMergedPREnds(repo, payload)
	if !ok {
		t.Fatal("expected squash ends")
	}
	wantBase := gitRev(t, repo, "HEAD^")
	if base != wantBase || head != merge {
		t.Fatalf("base=%s head=%s want %s %s", base, head, wantBase, merge)
	}
}

func initMergeRepo(t *testing.T, twoParents bool) string {
	t.Helper()
	repo := t.TempDir()
	runGit(t, repo, "init", "-b", "main")
	runGit(t, repo, "config", "user.email", "t@example.com")
	runGit(t, repo, "config", "user.name", "t")
	writeFile(t, repo, "a.txt", "a\n")
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-m", "base")
	if !twoParents {
		writeFile(t, repo, "c.txt", "c\n")
		runGit(t, repo, "add", "c.txt")
		runGit(t, repo, "commit", "-m", "squash-like")
		return repo
	}
	runGit(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "b.txt", "b\n")
	runGit(t, repo, "add", "b.txt")
	runGit(t, repo, "commit", "-m", "feature")
	runGit(t, repo, "checkout", "main")
	runGit(t, repo, "merge", "--no-ff", "-m", "merge", "feature")
	return repo
}

func gitRev(t *testing.T, repo, rev string) string {
	t.Helper()
	out, err := gitOutput(repo, "rev-parse", rev)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out)
}
