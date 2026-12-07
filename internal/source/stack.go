package source

import (
	"fmt"
	"path/filepath"
	"strconv"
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
		return stack, nil
	}
	mergedIntoRoot := branchTipsMergedInto(repo, root)
	nodes := make(map[string]*StackNode, len(infos))
	for _, info := range infos {
		if info.Name == root {
			continue
		}
		nodes[info.Name] = &StackNode{
			Branch:       info.Name,
			Parent:       root,
			Current:      info.Name == current,
			Merged:       mergedIntoRoot[info.Name],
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

func assignParents(repo string, nodes map[string]*StackNode, root string, prRows []prRow, mergedIntoRoot map[string]bool) {
	prBase := make(map[string]string, len(prRows))
	for _, row := range prRows {
		if row.HeadRefName != "" && row.BaseRefName != "" {
			prBase[row.HeadRefName] = row.BaseRefName
		}
	}
	if mergedIntoRoot == nil {
		mergedIntoRoot = branchTipsMergedInto(repo, root)
	}
	for name, node := range nodes {
		if base, ok := prBase[name]; ok {
			node.Parent = preferParent(base, root, nodes)
			continue
		}
		node.Parent = nearestParent(repo, name, root, nodes, mergedIntoRoot)
	}
}

func branchTipsMergedInto(repo, into string) map[string]bool {
	out, err := gitOutput(repo, "branch", "--merged", into, "--format=%(refname:short)")
	if err != nil {
		return nil
	}
	set := make(map[string]bool)
	for _, name := range nonEmptyLines(out) {
		set[name] = true
	}
	return set
}

func nearestParent(repo, branch, root string, nodes map[string]*StackNode, mergedIntoRoot map[string]bool) string {
	out, err := gitOutput(repo, "branch", "--merged", branch, "--format=%(refname:short)")
	if err != nil {
		return root
	}
	rootCount := revListCount(repo, root+".."+branch)
	if rootCount < 0 {
		return root
	}
	best := root
	bestCount := rootCount
	for _, name := range nonEmptyLines(out) {
		if name == branch || name == root {
			continue
		}
		if _, ok := nodes[name]; !ok {
			continue
		}
		if mergedIntoRoot[name] {
			continue
		}
		count := revListCount(repo, name+".."+branch)
		if count < 0 {
			continue
		}
		// Same tip → siblings, not parent/child.
		if count == 0 {
			continue
		}
		// Only nest when closer than the default branch.
		if count >= rootCount {
			continue
		}
		if count < bestCount {
			bestCount = count
			best = name
		}
	}
	return best
}

func revListCount(repo, rangeSpec string) int {
	countOut, err := gitOutput(repo, "rev-list", "--count", rangeSpec)
	if err != nil {
		return -1
	}
	count, err := strconv.Atoi(strings.TrimSpace(countOut))
	if err != nil {
		return -1
	}
	return count
}

func buildForest(nodes map[string]*StackNode, root string) []*StackNode {
	byName := make(map[string]*StackNode, len(nodes))
	for name, node := range nodes {
		byName[name] = node
		node.Children = nil
	}
	var tops []*StackNode
	for name, node := range byName {
		parent := node.Parent
		if parent == root || parent == "" {
			tops = append(tops, node)
			continue
		}
		if p, ok := byName[parent]; ok && !wouldCycle(byName, name, parent) {
			p.Children = append(p.Children, node)
			continue
		}
		tops = append(tops, node)
	}
	return tops
}

func wouldCycle(nodes map[string]*StackNode, child, parent string) bool {
	seen := map[string]bool{child: true}
	cur := parent
	for cur != "" {
		if seen[cur] {
			return true
		}
		seen[cur] = true
		n, ok := nodes[cur]
		if !ok {
			return false
		}
		cur = n.Parent
	}
	return false
}

// BranchEntry returns the default vs-parent entry for a stack node.
func BranchEntry(node *StackNode, root string) Entry {
	base := node.Parent
	if base == "" {
		base = root
	}
	label := node.Branch
	if node.Current {
		label += " *"
	}
	return Entry{
		Kind: KindBranch, ID: node.Branch, Label: label,
		Base: base, Available: true,
	}
}

// BranchVsDefaultEntry compares the branch against the repo default branch.
func BranchVsDefaultEntry(node *StackNode, root string) Entry {
	return Entry{
		Kind: KindBranch, ID: node.Branch, Label: fmt.Sprintf("vs %s", root),
		Base: root, Available: true,
	}
}

// BranchVsParentEntry is the explicit vs-parent variant label.
func BranchVsParentEntry(node *StackNode, root string) Entry {
	base := node.Parent
	if base == "" {
		base = root
	}
	return Entry{
		Kind: KindBranch, ID: node.Branch, Label: "vs parent",
		Base: base, Available: true,
	}
}
