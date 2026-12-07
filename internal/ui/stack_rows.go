package ui

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type sourceRow struct {
	label      string
	badges     []badge
	indent     int
	selectable bool
	entry      source.Entry
	nodeKey    string
	expandable bool
}

func (model Model) sourceRows() []sourceRow {
	rows := make([]sourceRow, 0, 32)
	rows = append(rows, model.sectionRows(localGroupKey, localGroupLabel, model.localChildRows())...)
	rows = append(rows, model.sectionRows(branchesGroupKey, branchesGroupLabel, model.groupedBranchRows())...)
	for _, remote := range model.stack.Remotes {
		key := remoteGroupKey(remote.Name)
		rows = append(rows, model.sectionRows(key, remote.Name, model.remoteChildRows(remote))...)
	}
	rows = append(rows, model.sectionRows(worktreesGroupKey, worktreesGroupLabel, model.worktreeChildRows())...)
	rows = append(rows, model.sectionRows(prsGroupKey, prsGroupLabel, model.prChildRows())...)
	if model.sourceFilter != "" {
		rows = keepAncestors(rows)
	}
	return rows
}

func remoteGroupKey(name string) string {
	return "group:remote:" + name
}

const (
	prefixFeature = "feature/"
	prefixZooid   = "zooid/"

	localGroupKey       = "group:local"
	localGroupLabel     = "local"
	branchesGroupKey    = "group:branches"
	branchesGroupLabel  = "branches"
	worktreesGroupKey   = "group:worktrees"
	worktreesGroupLabel = "worktrees"
	prsGroupKey         = "group:prs"
	prsGroupLabel       = "pull requests"
)

func prefixGroupKey(scope, prefix string) string {
	return "group:prefix:" + scope + ":" + prefix
}

func (model Model) sectionRows(key, label string, children []sourceRow) []sourceRow {
	return model.collapsibleRows(key, label, 0, children)
}

func (model Model) collapsibleRows(key, label string, indent int, children []sourceRow) []sourceRow {
	header := sourceRow{
		label: label, indent: indent,
		selectable: true, expandable: true, nodeKey: key,
	}
	if len(children) == 0 {
		if model.sourceFilter != "" {
			return nil
		}
		return []sourceRow{header}
	}
	if !model.expanded[key] && model.sourceFilter == "" {
		return []sourceRow{header}
	}
	return append([]sourceRow{header}, children...)
}

func (model Model) localChildRows() []sourceRow {
	rows := make([]sourceRow, 0, len(model.stack.Local))
	for _, entry := range model.stack.Local {
		if model.sourceFilter != "" && !containsFold(entry.Label, model.sourceFilter) {
			continue
		}
		rows = append(rows, sourceRow{
			label: entry.Label, indent: 1, selectable: true, entry: entry,
		})
	}
	return rows
}

func (model Model) groupedBranchRows() []sourceRow {
	var other []*source.StackNode
	for _, node := range model.stack.Nodes {
		if node == nil || node.OrphanPR || node.OrphanWT {
			continue
		}
		if prefixOwned(node) {
			continue
		}
		other = append(other, node)
	}
	rows := make([]sourceRow, 0, len(model.stack.Nodes)+2)
	for _, node := range other {
		rows = append(rows, model.flattenNode(node, 1, "")...)
	}
	rows = append(rows, model.prefixGroupRows(prefixFeature, model.prefixRoots(prefixFeature))...)
	rows = append(rows, model.prefixGroupRows(prefixZooid, model.prefixRoots(prefixZooid))...)
	return rows
}

// prefixRoots lists branches that belong in a prefix group and whose parent
// is outside that group, so a story nests its subtasks without also hanging
// the whole story under acceptance/develop.
func (model Model) prefixRoots(prefix string) []*source.StackNode {
	var roots []*source.StackNode
	var walk func([]*source.StackNode)
	walk = func(nodes []*source.StackNode) {
		for _, node := range nodes {
			if node == nil || node.OrphanPR || node.OrphanWT {
				continue
			}
			if strings.HasPrefix(node.Branch, prefix) {
				if !strings.HasPrefix(node.Parent, prefix) {
					roots = append(roots, node)
				}
				continue
			}
			walk(node.Children)
		}
	}
	walk(model.stack.Nodes)
	return roots
}

func prefixOwned(node *source.StackNode) bool {
	if node == nil {
		return false
	}
	return strings.HasPrefix(node.Branch, prefixFeature) || strings.HasPrefix(node.Branch, prefixZooid)
}

func (model Model) remoteChildRows(group source.RemoteGroup) []sourceRow {
	var other, feature, zooid []source.RemoteRef
	for _, ref := range group.Refs {
		switch {
		case strings.HasPrefix(ref.Name, prefixFeature):
			feature = append(feature, ref)
		case strings.HasPrefix(ref.Name, prefixZooid):
			zooid = append(zooid, ref)
		default:
			other = append(other, ref)
		}
	}
	rows := make([]sourceRow, 0, len(group.Refs)+2)
	rows = append(rows, model.remoteRefRows(other, group.Base, 1, "")...)
	rows = append(rows, model.remotePrefixRows(group.Name, prefixFeature, feature, group.Base)...)
	rows = append(rows, model.remotePrefixRows(group.Name, prefixZooid, zooid, group.Base)...)
	return rows
}

func (model Model) remotePrefixRows(remote, prefix string, refs []source.RemoteRef, base string) []sourceRow {
	if len(refs) == 0 {
		return nil
	}
	childRows := model.remoteRefRows(refs, base, 2, prefix)
	if len(childRows) == 0 {
		return nil
	}
	return model.collapsibleRows(prefixGroupKey("remote:"+remote, prefix), prefix, 1, childRows)
}

func (model Model) remoteRefRows(refs []source.RemoteRef, base string, indent int, stripPrefix string) []sourceRow {
	rows := make([]sourceRow, 0, len(refs))
	for _, ref := range refs {
		label := displayBranchLabel(ref.Name, stripPrefix)
		if model.sourceFilter != "" &&
			!containsFold(ref.Ref, model.sourceFilter) &&
			!containsFold(ref.Name, model.sourceFilter) &&
			!containsFold(label, model.sourceFilter) {
			continue
		}
		entry := source.RemoteBranchEntry(ref, base)
		rows = append(rows, sourceRow{
			label: label, indent: indent, selectable: true, entry: entry,
		})
	}
	return rows
}

func firstSelectableRow(rows []sourceRow) int {
	for i, row := range rows {
		if row.selectable && row.entry.Available {
			return i
		}
	}
	for i, row := range rows {
		if row.selectable && row.entry.Kind != "" {
			return i
		}
	}
	return -1
}

func nextSelectableRow(rows []sourceRow, from, delta int) int {
	if len(rows) == 0 {
		return -1
	}
	i := from
	for steps := 0; steps < len(rows); steps++ {
		i += delta
		if i < 0 || i >= len(rows) {
			return from
		}
		if rows[i].selectable {
			return i
		}
	}
	return from
}
