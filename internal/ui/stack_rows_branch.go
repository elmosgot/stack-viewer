package ui

import (
	"fmt"
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) prefixGroupRows(prefix string, nodes []*source.StackNode) []sourceRow {
	if len(nodes) == 0 {
		return nil
	}
	childRows := make([]sourceRow, 0)
	for _, node := range nodes {
		childRows = append(childRows, model.flattenNode(node, 2, prefix)...)
	}
	if len(childRows) == 0 {
		return nil
	}
	return model.collapsibleRows(prefixGroupKey("branches", prefix), prefix, 1, childRows)
}

func displayBranchLabel(branch, stripPrefix string) string {
	if stripPrefix == "" {
		return branch
	}
	if strings.HasPrefix(branch, stripPrefix) {
		rest := strings.TrimPrefix(branch, stripPrefix)
		if rest != "" {
			return rest
		}
	}
	return branch
}

func (model Model) flattenNode(node *source.StackNode, indent int, stripPrefix string) []sourceRow {
	if node == nil {
		return nil
	}
	label := displayBranchLabel(node.Branch, stripPrefix)
	badges := nodeBadges(node)
	match := model.sourceFilter == "" ||
		containsFold(node.Branch, model.sourceFilter) ||
		containsFold(label, model.sourceFilter) ||
		containsFold(badgesText(badges), model.sourceFilter)
	childRows := make([]sourceRow, 0)
	for _, child := range node.Children {
		if stripPrefix == "" && prefixOwned(child) {
			continue
		}
		childRows = append(childRows, model.flattenNode(child, indent+1, stripPrefix)...)
	}
	if !match && len(childRows) == 0 {
		return nil
	}

	var rows []sourceRow
	entry := source.BranchEntry(node, model.stack.Root)
	if node.OrphanPR && node.PR != nil {
		entry = source.Entry{
			Kind: source.KindPR, ID: fmt.Sprintf("%d", node.PR.Number),
			Label: node.Branch, Available: true, PR: node.PR,
		}
	}
	if node.OrphanWT {
		entry = source.Entry{
			Kind: source.KindWorktree, ID: node.WorktreePath,
			Label: node.Branch, Available: true,
			Base: source.WorktreeBaseForNode(node, model.stack.Root),
		}
	}
	rows = append(rows, sourceRow{
		label: label, badges: badges, indent: indent,
		selectable: true, entry: entry, nodeKey: node.Branch,
		expandable: !node.OrphanPR && !node.OrphanWT,
	})
	if model.expanded[node.Branch] {
		rows = append(rows, model.variantRows(node, indent+1)...)
	}
	rows = append(rows, childRows...)
	return rows
}

func (model Model) variantRows(node *source.StackNode, indent int) []sourceRow {
	root := model.stack.Root
	var rows []sourceRow
	if node.Branch != root && node.Parent != "" {
		rows = append(rows, sourceRow{
			label: "vs parent", indent: indent, selectable: true,
			entry: source.BranchVsParentEntry(node, root),
		})
		if node.Parent != root && root != "" {
			rows = append(rows, sourceRow{
				label: fmt.Sprintf("vs %s", root), indent: indent, selectable: true,
				entry: source.BranchVsDefaultEntry(node, root),
			})
		}
	}
	if node.WorktreePath != "" {
		rows = append(rows, sourceRow{
			label: "worktree changes", indent: indent, selectable: true,
			entry: source.Entry{
				Kind: source.KindWorktree, ID: node.WorktreePath,
				Label: "worktree changes", Available: true,
				Base: source.WorktreeBaseForNode(node, root),
			},
		})
	}
	if node.PR != nil {
		rows = append(rows, sourceRow{
			label: fmt.Sprintf("PR #%d", node.PR.Number), indent: indent, selectable: true,
			entry: source.Entry{
				Kind: source.KindPR, ID: fmt.Sprintf("%d", node.PR.Number),
				Label:     fmt.Sprintf("#%d %s", node.PR.Number, node.PR.Title),
				Available: true,
			},
		})
	}
	rows = append(rows, sourceRow{
		label: "commits…", indent: indent, selectable: true,
		entry:   source.Entry{Kind: kindCommitsPick, ID: node.Branch, Label: "commits…", Available: true},
		nodeKey: node.Branch,
	})
	if entry, ok := model.commitSelections[node.Branch]; ok {
		rows = append(rows, sourceRow{
			label: entry.Label, indent: indent, selectable: true, entry: entry,
			nodeKey: node.Branch,
		})
	}
	return rows
}
