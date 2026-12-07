package ui

import (
	"fmt"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) branchLeafRows(node *source.StackNode, indent int) []sourceRow {
	if node == nil {
		return nil
	}
	entry := source.BranchEntry(node, model.stack.Root)
	rows := []sourceRow{{
		label: filePathBase(node.Branch), badges: nodeBadges(node), indent: indent,
		selectable: true, entry: entry, nodeKey: node.Branch,
		expandable: true,
	}}
	if model.expanded[node.Branch] {
		rows = append(rows, model.variantRows(node, indent+1)...)
	}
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
