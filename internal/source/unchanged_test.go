package source

import (
	"strings"
	"testing"
)

func TestListFilesFiltersRestoredBranchPath(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "keep.txt", "stable\n")
	writeFile(t, repo, "tmp.txt", "base\n")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "base")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "feature")
	writeFile(t, repo, "tmp.txt", "edited\n")
	writeFile(t, repo, "keep.txt", "changed\n")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "edit")
	writeFile(t, repo, "tmp.txt", "base\n")
	runGit(t, repo, "add", "tmp.txt")
	runGit(t, repo, "commit", "-m", "restore tmp")

	entry := Entry{Kind: KindBranch, ID: "feature", Base: "main", Available: true}
	files, err := ListFiles(repo, entry)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, f := range files {
		paths[f.Path] = true
	}
	if paths["tmp.txt"] {
		t.Fatalf("restored path still listed: %+v", files)
	}
	if !paths["keep.txt"] {
		t.Fatalf("real change missing: %+v", files)
	}
}

func TestListFilesFiltersRestoredCommitRange(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "f.txt", "base\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "base")
	runGit(t, repo, "branch", "-M", "main")

	writeFile(t, repo, "f.txt", "edited\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "edit")
	c1 := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	writeFile(t, repo, "f.txt", "base\n")
	runGit(t, repo, "add", "f.txt")
	runGit(t, repo, "commit", "-m", "restore")
	c2 := strings.TrimSpace(runGitOut(t, repo, "rev-parse", "HEAD"))

	files, err := ListFiles(repo, CommitsEntry([]string{c1, c2}))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("expected empty after restore, got %+v", files)
	}
}

func TestListFilesFiltersModeOnlyBranchPath(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "script.sh", "#!/bin/sh\necho hi\n")
	runGit(t, repo, "add", "script.sh")
	runGit(t, repo, "commit", "-m", "base")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "feature")
	runGit(t, repo, "update-index", "--chmod=+x", "script.sh")
	runGit(t, repo, "commit", "-m", "chmod")

	raw, err := listBranchFiles(repo, "feature", "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Skip("git did not report mode-only change")
	}

	entry := Entry{Kind: KindBranch, ID: "feature", Base: "main", Available: true}
	files, err := ListFiles(repo, entry)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Path == "script.sh" {
			t.Fatalf("mode-only path not filtered: %+v", files)
		}
	}
}

func TestFilterTextChangesKeepsLoadErrors(t *testing.T) {
	entry := Entry{Kind: KindBranch, ID: "missing", Base: "main", Available: true}
	files, err := filterTextChanges("/nonexistent", entry, []FileInfo{
		{Path: "a.txt", Status: StatusModify},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != "a.txt" {
		t.Fatalf("want kept on error: %+v", files)
	}
}

func TestListFilesFiltersBlankLineOnlyBranchPath(t *testing.T) {
	repo := initRepo(t)
	body := "class Foo {\n    public function bar() {}\n}\n"
	writeFile(t, repo, "Repo.php", body)
	runGit(t, repo, "add", "Repo.php")
	runGit(t, repo, "commit", "-m", "base")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "feature")
	// Same as PR 1504 DMSFileRepository: trailing blank line before closing brace.
	writeFile(t, repo, "Repo.php", "class Foo {\n    public function bar() {}\n\n}\n")
	runGit(t, repo, "add", "Repo.php")
	runGit(t, repo, "commit", "-m", "blank line")

	raw, err := listBranchFiles(repo, "feature", "main")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("git should still list blank-line change")
	}

	entry := Entry{Kind: KindBranch, ID: "feature", Base: "main", Available: true}
	files, err := ListFiles(repo, entry)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("blank-line-only should be filtered: %+v", files)
	}
}

func TestSignificantTextIgnoresBlankAndTrailingWS(t *testing.T) {
	if hasMeaningfulTextChange("a\n}\n", "a\n\n}\n") {
		t.Fatal("blank line only")
	}
	if hasMeaningfulTextChange("a  \n", "a\n") {
		t.Fatal("trailing ws only")
	}
	if !hasMeaningfulTextChange("a\n", "b\n") {
		t.Fatal("real change")
	}
}
