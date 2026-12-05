package source

import (
	"fmt"
	"path/filepath"
	"strings"
)

func listWorktreeEntries(repo string) []Entry {
	out, err := gitOutput(repo, "worktree", "list", "--porcelain")
	if err != nil {
		return []Entry{{
			Kind: KindWorktree, Label: "Worktrees", Available: false,
			Reason: "could not list worktrees",
		}}
	}
	absRepo, _ := filepath.Abs(repo)
	entries := worktreeEntries(out, absRepo)
	if len(entries) == 0 {
		return []Entry{{
			Kind: KindWorktree, Label: "Worktrees (none)", Available: false,
			Reason: "no additional worktrees",
		}}
	}
	return entries
}

func worktreeEntries(out, absRepo string) []Entry {
	entries := make([]Entry, 0)
	for _, block := range strings.Split(out, "\n\n") {
		path, branch := parseWorktreeBlock(block)
		if path == "" {
			continue
		}
		absPath, _ := filepath.Abs(path)
		if absPath == absRepo {
			continue
		}
		label := filepath.Base(path)
		if branch != "" {
			label = fmt.Sprintf("%s (%s)", label, branch)
		}
		entries = append(entries, Entry{
			Kind: KindWorktree, ID: path, Label: label, Available: true,
		})
	}
	return entries
}

func parseWorktreeBlock(block string) (path, branch string) {
	for _, line := range strings.Split(block, "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			path = strings.TrimPrefix(line, "worktree ")
		case strings.HasPrefix(line, "branch "):
			branch = strings.TrimPrefix(strings.TrimPrefix(line, "branch "), "refs/heads/")
		}
	}
	return path, branch
}

func worktreeBase(repo, worktreePath string) string {
	upstream, err := gitOutput(worktreePath, "rev-parse", "--abbrev-ref", "@{upstream}")
	if err == nil {
		return strings.TrimSpace(upstream)
	}
	return defaultBranch(repo)
}

func listWorktreeFiles(repo, worktreePath string) ([]FileInfo, error) {
	base := worktreeBase(repo, worktreePath)
	out, err := gitOutput(worktreePath, "diff", "--name-status", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func loadWorktreeBodies(repo, worktreePath string, info FileInfo) (FileBodies, error) {
	base := worktreeBase(repo, worktreePath)
	return loadRangeBodies(worktreePath, base, "HEAD", info)
}
