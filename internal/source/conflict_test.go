package source

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUnmergedBodiesAvoidAmbiguousShow(t *testing.T) {
	repo := makeConflictRepo(t)
	stages, err := UnmergedStages(repo, "f.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !pathUnmerged(stages) {
		t.Fatalf("expected unmerged stages, got %+v", stages)
	}

	working, err := listWorkingFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	var conflict FileInfo
	found := false
	for _, f := range working {
		if f.Path == "f.txt" {
			conflict = f
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("working missing conflict: %+v", working)
	}
	if conflict.Status != StatusConflict {
		t.Fatalf("status: %s", conflict.Status)
	}

	bodies, err := loadWorkingBodies(repo, conflict)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(bodies.Before, "ours") {
		t.Fatalf("before want ours side, got %q", bodies.Before)
	}
	if !strings.Contains(bodies.After, "<<<<<<<") && !strings.Contains(bodies.After, "theirs") {
		t.Fatalf("after want WT conflict or theirs, got %q", bodies.After)
	}

	stagedBodies, err := loadStagedBodies(repo, conflict)
	if err != nil {
		t.Fatal(err)
	}
	if stagedBodies.Before == "" {
		t.Fatal("staged before empty")
	}
}

func TestResolveConflictOursTheirsBoth(t *testing.T) {
	t.Run("ours", func(t *testing.T) {
		repo := makeConflictRepo(t)
		if err := ResolveConflict(repo, "f.txt", ConflictOurs); err != nil {
			t.Fatal(err)
		}
		assertCleanPath(t, repo, "f.txt")
		body := readRepoFile(t, repo, "f.txt")
		if !strings.Contains(body, "ours") || strings.Contains(body, "<<<<<<<") {
			t.Fatalf("ours body: %q", body)
		}
	})
	t.Run("theirs", func(t *testing.T) {
		repo := makeConflictRepo(t)
		if err := ResolveConflict(repo, "f.txt", ConflictTheirs); err != nil {
			t.Fatal(err)
		}
		assertCleanPath(t, repo, "f.txt")
		body := readRepoFile(t, repo, "f.txt")
		if !strings.Contains(body, "theirs") || strings.Contains(body, "<<<<<<<") {
			t.Fatalf("theirs body: %q", body)
		}
	})
	t.Run("both", func(t *testing.T) {
		repo := makeConflictRepo(t)
		if err := ResolveConflict(repo, "f.txt", ConflictBoth); err != nil {
			t.Fatal(err)
		}
		assertCleanPath(t, repo, "f.txt")
		body := readRepoFile(t, repo, "f.txt")
		if strings.Contains(body, "<<<<<<<") {
			t.Fatalf("both left markers: %q", body)
		}
		if !strings.Contains(body, "ours") || !strings.Contains(body, "theirs") {
			t.Fatalf("both want both sides: %q", body)
		}
	})
}

func makeConflictRepo(t *testing.T) string {
	t.Helper()
	repo := initRepo(t)
	writeFile(t, repo, "f.txt", "base\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "base")
	baseBranch := strings.TrimSpace(mustGitOutput(t, repo, "branch", "--show-current"))
	runGit(t, repo, "checkout", "-b", "other")
	writeFile(t, repo, "f.txt", "theirs line\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "theirs")
	runGit(t, repo, "checkout", baseBranch)
	writeFile(t, repo, "f.txt", "ours line\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "ours")
	out := mergeAllowFail(t, repo, "other")
	if !pathHasUnmergedStages(repo, "f.txt") {
		t.Fatalf("expected conflict, merge out: %s", out)
	}
	return repo
}

func mustGitOutput(t *testing.T, repo string, args ...string) string {
	t.Helper()
	out, err := gitOutput(repo, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func mergeAllowFail(t *testing.T, repo, branch string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", repo, "merge", "--no-edit", branch) // #nosec G204
	out, _ := cmd.CombinedOutput()
	return string(out)
}

func assertCleanPath(t *testing.T, repo, path string) {
	t.Helper()
	stages, err := UnmergedStages(repo, path)
	if err != nil {
		t.Fatal(err)
	}
	if pathUnmerged(stages) {
		t.Fatalf("still unmerged: %+v", stages)
	}
	unmerged, err := listUnmergedFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range unmerged {
		if f.Path == path {
			t.Fatalf("still listed unmerged: %+v", unmerged)
		}
	}
}

func readRepoFile(t *testing.T, repo, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, path)) // #nosec G304
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
