package source

import (
	"fmt"
	"strconv"
	"strings"
)

func assignParents(
	repo string,
	nodes map[string]*StackNode,
	root string,
	prRows []prRow,
	mergedIntoRoot map[string]bool,
) {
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
		if name == root {
			node.Parent = ""
			continue
		}
		if story := resolveStoryParent(repo, name, nodes); story != "" {
			node.Parent = story
			continue
		}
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
		// Root is listed as its own top; branches whose parent is the default
		// stay siblings of root (not nested under it).
		if parent == "" || parent == root {
			tops = append(tops, node)
			continue
		}
		if p, ok := byName[parent]; ok && !wouldCycle(byName, name, parent) {
			p.Children = append(p.Children, node)
			continue
		}
		tops = append(tops, node)
	}
	for i, node := range tops {
		if node.Branch == root {
			tops[0], tops[i] = tops[i], tops[0]
			break
		}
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
