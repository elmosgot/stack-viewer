package ui

import (
	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) worktreeChildRows() []sourceRow {
	rows := make([]sourceRow, 0)
	seen := make(map[string]bool)
	var walk func([]*source.StackNode)
	walk = func(nodes []*source.StackNode) {
		for _, node := range nodes {
			if node == nil {
				continue
			}
			rows = append(rows, model.worktreeRow(node, seen)...)
			walk(node.Children)
		}
	}
	walk(model.stack.Nodes)
	return rows
}

func (model Model) worktreeRow(node *source.StackNode, seen map[string]bool) []sourceRow {
	if node.WorktreePath == "" || seen[node.WorktreePath] {
		return nil
	}
	seen[node.WorktreePath] = true
	label := node.Branch
	if model.sourceFilter != "" &&
		!containsFold(label, model.sourceFilter) &&
		!containsFold(node.WorktreePath, model.sourceFilter) {
		return nil
	}
	row := sourceRow{
		label: label, indent: 1, selectable: true,
		entry: source.Entry{
			Kind: source.KindWorktree, ID: node.WorktreePath,
			Label: label, Available: true,
			Base: source.WorktreeBaseForNode(node, model.stack.Root),
		},
	}
	if !node.OrphanWT {
		row.badges = []badge{{text: "wt", color: badgeMuted}}
	}
	return []sourceRow{row}
}
