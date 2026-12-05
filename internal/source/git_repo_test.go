package source

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestWorkingAndStaged(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "a.txt", "one\n")
	runGit(t, repo, "add", "a.txt")
	runGit(t, repo, "commit", "-m", "init")
	writeFile(t, repo, "a.txt", "two\n")
	writeFile(t, repo, "b.txt", "new\n")
	assertWorking(t, repo)
	assertStaged(t, repo)
}

func assertWorking(t *testing.T, repo string) {
	t.Helper()
	files, err := listWorkingFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 2 {
		t.Fatalf("working files: %+v", files)
	}
	bodies, err := loadWorkingBodies(repo, FileInfo{Path: "a.txt", Status: StatusModify})
	if err != nil {
		t.Fatal(err)
	}
	if bodies.Before != "one\n" || bodies.After != "two\n" {
		t.Fatalf("bodies: %+v", bodies)
	}
}

func assertStaged(t *testing.T, repo string) {
	t.Helper()
	runGit(t, repo, "add", "b.txt")
	staged, err := listStagedFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(staged) != 1 || staged[0].Path != "b.txt" {
		t.Fatalf("staged: %+v", staged)
	}
}

func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	return dir
}

func runGit(t *testing.T, repo string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", repo}, args...)...) // #nosec G204
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v (%s)", args, err, out)
	}
}

func writeFile(t *testing.T, repo, path, body string) {
	t.Helper()
	full := filepath.Join(repo, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}
