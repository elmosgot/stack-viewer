package source

import (
	"fmt"
	"path/filepath"
	"strings"
)

// BuildStack builds the unified local + branch stack for a repository.
func BuildStack(repo string) (Stack, error) {
	if !gitOK(repo, "rev-parse", "--is-inside-work-tree") {
		return Stack{}, fmt.Errorf("%s is not a git repository", repo)
	}
	root := defaultBranch(repo)
	stack := Stack{Root: root}
	stack.Local = append(stack.Local,
		Entry{Kind: KindWorking, ID: "working", Label: "Working tree", Available: true},
		Entry{Kind: KindStaged, ID: "staged", Label: "Staged", Available: true},
	)
	stack.Local = append(stack.Local, listStashEntries(repo)...)

	current, _ := gitOutput(repo, "branch", "--show-current")
	current = strings.TrimSpace(current)

	infos, err := listBranchRefInfos(repo)
	if err != nil {
		// Local/stash entries remain useful even if branch listing fails.
		return stack, nil //nolint:nilerr
	}
	mergedIntoRoot := branchTipsMergedInto(repo, root)
	nodes := make(map[string]*StackNode, len(infos))
	for _, info := range infos {
		parent := root
		if info.Name == root {
			parent = ""
		}
		nodes[info.Name] = &StackNode{
			Branch:       info.Name,
			Parent:       parent,
			Current:      info.Name == current,
			Merged:       info.Name != root && mergedIntoRoot[info.Name],
			Upstream:     info.Upstream,
			UpstreamGone: info.UpstreamGone,
			Ahead:        info.Ahead,
			Behind:       info.Behind,
			LastCommit:   info.LastCommit,
		}
	}

	orphans := attachWorktrees(repo, nodes, root)
	markDirtyWorktrees(repo, nodes, orphans)
	prRows, _ := fetchPRRows(repo)
	orphans = append(orphans, attachPRs(prRows, nodes, root)...)
	assignParents(repo, nodes, root, prRows, mergedIntoRoot)
	stack.Nodes = buildForest(nodes, root)
	stack.Nodes = append(stack.Nodes, orphans...)
	stack.Remotes = listRemoteGroups(repo, root)
	return stack, nil
}

func attachWorktrees(repo string, nodes map[string]*StackNode, root string) []*StackNode {
	out, err := gitOutput(repo, "worktree", "list", "--porcelain")
	if err != nil {
		return nil
	}
	absRepo, _ := filepath.Abs(repo)
	var orphans []*StackNode
	for _, block := range strings.Split(out, "\n\n") {
		path, branch := parseWorktreeBlock(block)
		if path == "" {
			continue
		}
		absPath, _ := filepath.Abs(path)
		if absPath == absRepo {
			continue
		}
		if branch != "" {
			if node, ok := nodes[branch]; ok {
				node.WorktreePath = path
				continue
			}
		}
		label := filepath.Base(path)
		if branch != "" {
			label = fmt.Sprintf("%s (%s)", label, branch)
		}
		orphans = append(orphans, &StackNode{
			Branch:       label,
			Parent:       root,
			WorktreePath: path,
			OrphanWT:     true,
		})
	}
	return orphans
}

func attachPRs(rows []prRow, nodes map[string]*StackNode, root string) []*StackNode {
	var orphans []*StackNode
	for _, row := range rows {
		info := prInfoFromRow(row)
		if row.HeadRefName != "" {
			if node, ok := nodes[row.HeadRefName]; ok {
				node.PR = info
				continue
			}
		}
		parent := preferParent(row.BaseRefName, root, nodes)
		orphans = append(orphans, &StackNode{
			Branch:   fmt.Sprintf("PR #%d", row.Number),
			Parent:   parent,
			PR:       info,
			OrphanPR: true,
		})
	}
	return orphans
}

func preferParent(base, root string, nodes map[string]*StackNode) string {
	if base == "" || base == root {
		return root
	}
	if _, ok := nodes[base]; ok {
		return base
	}
	return root
}
