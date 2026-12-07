package source

import (
	"fmt"
	"strings"
	"sync"
)

// ListCommits returns commits for tip, optionally limited to base..tip.
// When all is true, or base is empty/equal to tip, lists recent tip history.
func ListCommits(repo, base, tip string, all bool) ([]Commit, error) {
	args := []string{
		"log", "--format=%H%x00%s%x00%an%x00%ad", "--date=short",
	}
	if all || base == "" || base == tip {
		args = append(args, "-n", "500", tip)
	} else {
		args = append(args, base+".."+tip)
	}
	out, err := gitOutput(repo, args...)
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 4 {
			continue
		}
		commits = append(commits, Commit{
			SHA: parts[0], Subject: parts[1], Author: parts[2], Date: parts[3],
		})
	}
	return commits, nil
}

// CommitsEntry builds a KindCommits entry from selected SHAs.
func CommitsEntry(shas []string) Entry {
	id := strings.Join(shas, ",")
	label := fmt.Sprintf("%d commits", len(shas))
	if len(shas) == 1 {
		label = "1 commit"
	}
	return Entry{Kind: KindCommits, ID: id, Label: label, Available: true}
}

type commitBuild struct {
	baseTree   string
	resultTree string
	conflicts  []string
}

var (
	commitCacheMu sync.Mutex
	commitCache   = map[string]commitBuild{}
)

func listCommitFiles(repo, id string) ([]FileInfo, error) {
	build, err := ensureCommitBuild(repo, id)
	if err != nil {
		return nil, err
	}
	out, err := gitOutput(repo, "diff-tree", "-r", "--name-status", build.baseTree, build.resultTree)
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func loadCommitBodies(repo, id string, info FileInfo) (FileBodies, error) {
	build, err := ensureCommitBuild(repo, id)
	if err != nil {
		return FileBodies{}, err
	}
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	if info.Status != StatusAdd {
		bodies.Before, _ = showBlob(repo, build.baseTree, info.Path)
	}
	if info.Status != StatusDelete {
		after, err := showBlob(repo, build.resultTree, info.Path)
		if err != nil {
			return bodies, err
		}
		bodies.After = after
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}

// CommitConflicts returns SHAs skipped while building id, if any.
func CommitConflicts(repo, id string) []string {
	build, err := ensureCommitBuild(repo, id)
	if err != nil {
		return nil
	}
	return append([]string(nil), build.conflicts...)
}

func ensureCommitBuild(repo, id string) (commitBuild, error) {
	commitCacheMu.Lock()
	if cached, ok := commitCache[id]; ok {
		commitCacheMu.Unlock()
		return cached, nil
	}
	commitCacheMu.Unlock()

	shas := nonEmptyLines(strings.ReplaceAll(id, ",", "\n"))
	if len(shas) == 0 {
		return commitBuild{}, fmt.Errorf("no commits selected")
	}
	ordered, err := topoOrder(repo, shas)
	if err != nil {
		return commitBuild{}, err
	}
	build, err := buildCommitTrees(repo, ordered)
	if err != nil {
		return commitBuild{}, err
	}

	commitCacheMu.Lock()
	commitCache[id] = build
	commitCacheMu.Unlock()
	return build, nil
}

func topoOrder(repo string, shas []string) ([]string, error) {
	want := make(map[string]bool, len(shas))
	for _, sha := range shas {
		full, err := gitOutput(repo, "rev-parse", sha)
		if err != nil {
			return nil, err
		}
		want[strings.TrimSpace(full)] = true
	}
	args := append([]string{"rev-list", "--reverse", "--topo-order"}, shas...)
	out, err := gitOutput(repo, args...)
	if err != nil {
		return nil, err
	}
	var ordered []string
	for _, line := range nonEmptyLines(out) {
		if want[line] {
			ordered = append(ordered, line)
		}
	}
	if len(ordered) == 0 {
		return nil, fmt.Errorf("could not order commits")
	}
	return ordered, nil
}
