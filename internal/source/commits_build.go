package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
	defer func() { _ = os.RemoveAll(dir) }() // #nosec G301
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
		// Root commits have no parent; fall back to the empty tree.
		return emptyTreeOID, nil //nolint:nilerr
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
