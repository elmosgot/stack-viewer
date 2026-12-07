package source

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// ListCommits returns commits for tip, optionally limited to base..tip.
func ListCommits(repo, base, tip string, all bool) ([]Commit, error) {
	args := []string{
		"log", "--format=%H%x00%s%x00%an%x00%ad", "--date=short",
	}
	if all || base == "" {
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

func buildCommitTrees(repo string, ordered []string) (commitBuild, error) {
	oldest := ordered[0]
	baseTree, err := parentTree(repo, oldest)
	if err != nil {
		return commitBuild{}, err
	}

	dir, err := os.MkdirTemp("", "stack-viewer-commits-*")
	if err != nil {
		return commitBuild{}, err
	}
	defer os.RemoveAll(dir) // #nosec G301
	index := filepath.Join(dir, "index")

	env := append(os.Environ(), "GIT_INDEX_FILE="+index)
	if err := gitEnv(repo, env, "read-tree", baseTree); err != nil {
		return commitBuild{}, err
	}

	goodTree := baseTree
	var conflicts []string
	for _, sha := range ordered {
		if err := applyCommitToIndex(repo, env, sha); err != nil {
			conflicts = append(conflicts, shortSHA(sha))
			_ = gitEnv(repo, env, "read-tree", goodTree)
			continue
		}
		next, err := gitEnvOutput(repo, env, "write-tree")
		if err != nil {
			conflicts = append(conflicts, shortSHA(sha))
			_ = gitEnv(repo, env, "read-tree", goodTree)
			continue
		}
		goodTree = strings.TrimSpace(next)
	}

	return commitBuild{
		baseTree:   baseTree,
		resultTree: goodTree,
		conflicts:  conflicts,
	}, nil
}

func parentTree(repo, commit string) (string, error) {
	parent, err := gitOutput(repo, "rev-parse", commit+"^")
	if err != nil {
		return emptyTreeOID, nil
	}
	tree, err := gitOutput(repo, "rev-parse", strings.TrimSpace(parent)+"^{tree}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(tree), nil
}

// applyCommitToIndex updates the temp index with the end-state blobs of one commit.
func applyCommitToIndex(repo string, env []string, sha string) error {
	files, err := commitNameStatus(repo, sha)
	if err != nil {
		return err
	}
	for _, file := range files {
		if file.Status != StatusAdd {
			parentBlob, _ := gitOutput(repo, "rev-parse", sha+"^:"+file.Path)
			parentBlob = strings.TrimSpace(parentBlob)
			indexBlob := indexBlobOID(repo, env, file.Path)
			if parentBlob != indexBlob {
				return fmt.Errorf("context mismatch for %s", file.Path)
			}
		}
		if file.Status == StatusDelete {
			if err := gitEnv(repo, env, "update-index", "--force-remove", "--", file.Path); err != nil {
				return err
			}
			continue
		}
		blob, err := gitOutput(repo, "rev-parse", sha+":"+file.Path)
		if err != nil {
			return err
		}
		mode := "100644"
		if ls, err := gitOutput(repo, "ls-tree", sha, "--", file.Path); err == nil {
			if fields := strings.Fields(ls); len(fields) > 0 {
				mode = fields[0]
			}
		}
		info := mode + "," + strings.TrimSpace(blob) + "," + file.Path
		if err := gitEnv(repo, env, "update-index", "--add", "--cacheinfo", info); err != nil {
			return err
		}
	}
	return nil
}

func commitNameStatus(repo, sha string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "diff-tree", "-r", "--name-status", sha+"^", sha)
	if err != nil {
		out, err = gitOutput(repo, "diff-tree", "-r", "--name-status", "--root", sha)
		if err != nil {
			return nil, err
		}
	}
	return parseNameStatus(out), nil
}

func indexBlobOID(repo string, env []string, path string) string {
	out, err := gitEnvOutput(repo, env, "ls-files", "--stage", "--", path)
	if err != nil {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) < 2 {
		return ""
	}
	return fields[1]
}

// emptyTreeOID is the well-known SHA-1 of an empty git tree.
const emptyTreeOID = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

func gitEnv(repo string, env []string, args ...string) error {
	_, err := gitEnvOutput(repo, env, args...)
	return err
}

func gitEnvOutput(repo string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...) // #nosec G204
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
