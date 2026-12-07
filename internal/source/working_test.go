package source

import "testing"

func TestListWorkingFilesMarksUntracked(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "tracked.txt", "one\n")
	runGit(t, repo, "add", "tracked.txt")
	runGit(t, repo, "commit", "-m", "init")
	writeFile(t, repo, "tracked.txt", "two\n")
	writeFile(t, repo, "brand-new.txt", "fresh\n")
	writeFile(t, repo, "pkg/extra.go", "package pkg\n")

	files, err := listWorkingFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]Status{}
	for _, f := range files {
		byPath[f.Path] = f.Status
	}
	if byPath["tracked.txt"] != StatusModify {
		t.Fatalf("tracked.txt=%q want modify (%+v)", byPath["tracked.txt"], files)
	}
	if byPath["brand-new.txt"] != StatusUntracked {
		t.Fatalf("brand-new.txt=%q want untracked (%+v)", byPath["brand-new.txt"], files)
	}
	if byPath["pkg/extra.go"] != StatusUntracked {
		t.Fatalf("pkg/extra.go=%q want untracked (%+v)", byPath["pkg/extra.go"], files)
	}
}

func TestIsNewFile(t *testing.T) {
	if !IsNewFile(StatusAdd) || !IsNewFile(StatusUntracked) {
		t.Fatal("add and untracked should be new")
	}
	if IsNewFile(StatusModify) || IsNewFile(StatusDelete) {
		t.Fatal("modify/delete are not new")
	}
}
