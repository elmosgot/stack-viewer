package source

import (
	"path/filepath"
	"testing"
	"time"
)

func TestParseUpstreamTrack(t *testing.T) {
	cases := []struct {
		in            string
		gone          bool
		ahead, behind int
	}{
		{"", false, 0, 0},
		{"[]", false, 0, 0},
		{"[gone]", true, 0, 0},
		{"[ahead 2]", false, 2, 0},
		{"[behind 3]", false, 0, 3},
		{"[ahead 2, behind 3]", false, 2, 3},
	}
	for _, tc := range cases {
		gone, ahead, behind := parseUpstreamTrack(tc.in)
		if gone != tc.gone || ahead != tc.ahead || behind != tc.behind {
			t.Fatalf("%q -> gone=%v ahead=%d behind=%d", tc.in, gone, ahead, behind)
		}
	}
}

func TestParseBranchRefInfos(t *testing.T) {
	out := "feature/a\x00origin/feature/a\x00[ahead 1, behind 2]\x001700000000\n" +
		"feature/b\x00\x00\x001700000001\n" +
		"feature/c\x00origin/feature/c\x00[gone]\x001700000002\n"
	infos := parseBranchRefInfos(out)
	if len(infos) != 3 {
		t.Fatalf("len=%d", len(infos))
	}
	if infos[0].Upstream != "origin/feature/a" || infos[0].Ahead != 1 || infos[0].Behind != 2 {
		t.Fatalf("a=%+v", infos[0])
	}
	if infos[0].LastCommit.IsZero() {
		t.Fatal("expected last commit")
	}
	if infos[1].Upstream != "" || infos[1].UpstreamGone {
		t.Fatalf("b=%+v", infos[1])
	}
	if !infos[2].UpstreamGone {
		t.Fatalf("c=%+v", infos[2])
	}
}

func TestBuildStackBranchStatusFlags(t *testing.T) {
	repo := initRepo(t)
	writeFile(t, repo, "root.txt", "root\n")
	runGit(t, repo, "add", "root.txt")
	runGit(t, repo, "commit", "-m", "init")
	runGit(t, repo, "branch", "-M", "main")

	runGit(t, repo, "checkout", "-b", "merged-feature")
	writeFile(t, repo, "m.txt", "m\n")
	runGit(t, repo, "add", "m.txt")
	runGit(t, repo, "commit", "-m", "merged")
	runGit(t, repo, "checkout", "main")
	runGit(t, repo, "merge", "--no-ff", "merged-feature", "-m", "merge feature")

	runGit(t, repo, "checkout", "-b", "local-only")
	writeFile(t, repo, "l.txt", "l\n")
	runGit(t, repo, "add", "l.txt")
	runGit(t, repo, "commit", "-m", "local")
	runGit(t, repo, "checkout", "main")

	wt := filepath.Join(t.TempDir(), "wt-local")
	runGit(t, repo, "worktree", "add", wt, "local-only")
	writeFile(t, wt, "dirty.txt", "dirty\n")

	stack, err := BuildStack(repo)
	if err != nil {
		t.Fatal(err)
	}
	merged := findNode(stack.Nodes, "merged-feature")
	if merged == nil || !merged.Merged {
		t.Fatalf("merged-feature=%+v", merged)
	}
	local := findNode(stack.Nodes, "local-only")
	if local == nil {
		t.Fatal("missing local-only")
	}
	if local.Upstream != "" || local.UpstreamGone {
		t.Fatalf("local upstream=%q gone=%v", local.Upstream, local.UpstreamGone)
	}
	if local.WorktreePath == "" || !local.Dirty {
		t.Fatalf("expected dirty worktree on local-only: %+v", local)
	}
	if local.LastCommit.IsZero() || time.Since(local.LastCommit) > time.Hour {
		t.Fatalf("last commit=%v", local.LastCommit)
	}
}
