package ui

import (
	"sort"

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
	localGroupKey       = "group:local"
	localGroupLabel     = "local"
	branchesGroupKey    = "group:branches"
	branchesGroupLabel  = "branches"
	worktreesGroupKey   = "group:worktrees"
	worktreesGroupLabel = "worktrees"
	prsGroupKey         = "group:prs"
	prsGroupLabel       = "pull requests"
)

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
	nodes := collectBranchNodes(model.stack.Nodes)
	sort.SliceStable(nodes, func(i, j int) bool {
		return nodes[i].Branch < nodes[j].Branch
	})
	filtered := make([]*source.StackNode, 0, len(nodes))
	for _, node := range nodes {
		if model.branchMatchesFilter(node) {
			filtered = append(filtered, node)
		}
	}
	return model.pathGroupedNodeRows(filtered)
}

func collectBranchNodes(nodes []*source.StackNode) []*source.StackNode {
	out := make([]*source.StackNode, 0)
	var walk func([]*source.StackNode)
	walk = func(list []*source.StackNode) {
		for _, node := range list {
			if node == nil || node.OrphanPR || node.OrphanWT {
				continue
			}
			out = append(out, node)
			walk(node.Children)
		}
	}
	walk(nodes)
	return out
}

func (model Model) branchMatchesFilter(node *source.StackNode) bool {
	if model.sourceFilter == "" {
		return true
	}
	label := filePathBase(node.Branch)
	return containsFold(node.Branch, model.sourceFilter) ||
		containsFold(label, model.sourceFilter) ||
		containsFold(badgesText(nodeBadges(node)), model.sourceFilter)
}

func pathGroupKey(scope, fullDir string) string {
	return "group:path:" + scope + ":" + fullDir
}

func (model Model) pathGroupedNodeRows(nodes []*source.StackNode) []sourceRow {
	paths := make([]string, len(nodes))
	for i, node := range nodes {
		paths[i] = node.Branch
	}
	return model.emitPathGroupedRows("branches", buildPathListRows(paths), 1, func(idx, depth int) []sourceRow {
		return model.branchLeafRows(nodes[idx], depth)
	})
}

// emitPathGroupedRows turns flat path-list rows into collapsible folder headers.
// baseDepth is the indent under the parent section (typically 1).
func (model Model) emitPathGroupedRows(
	scope string,
	grouped []pathListRow,
	baseDepth int,
	leafFn func(pathIdx, depth int) []sourceRow,
) []sourceRow {
	rows := make([]sourceRow, 0, len(grouped))
	for i := 0; i < len(grouped); {
		item := grouped[i]
		depth := item.depth + baseDepth
		if item.kind == pathListLeaf {
			rows = append(rows, leafFn(item.pathIdx, depth)...)
			i++
			continue
		}
		if item.dir == "" {
			i++
			continue
		}
		j := i + 1
		for j < len(grouped) && grouped[j].depth > item.depth {
			j++
		}
		childRows := model.emitPathGroupedRows(scope, grouped[i+1:j], baseDepth, leafFn)
		rows = append(rows, model.collapsibleRows(
			pathGroupKey(scope, item.full), item.dir+"/", depth, childRows,
		)...)
		i = j
	}
	return rows
}

func (model Model) remoteChildRows(group source.RemoteGroup) []sourceRow {
	refs := append([]source.RemoteRef(nil), group.Refs...)
	sort.SliceStable(refs, func(i, j int) bool {
		return refs[i].Name < refs[j].Name
	})
	filtered := make([]source.RemoteRef, 0, len(refs))
	for _, ref := range refs {
		if model.remoteRefMatchesFilter(ref) {
			filtered = append(filtered, ref)
		}
	}
	return model.pathGroupedRemoteRows(group.Name, filtered, group.Base)
}

func (model Model) remoteRefMatchesFilter(ref source.RemoteRef) bool {
	if model.sourceFilter == "" {
		return true
	}
	label := filePathBase(ref.Name)
	return containsFold(ref.Ref, model.sourceFilter) ||
		containsFold(ref.Name, model.sourceFilter) ||
		containsFold(label, model.sourceFilter)
}

func (model Model) pathGroupedRemoteRows(remote string, refs []source.RemoteRef, base string) []sourceRow {
	paths := make([]string, len(refs))
	for i, ref := range refs {
		paths[i] = ref.Name
	}
	return model.emitPathGroupedRows("remote:"+remote, buildPathListRows(paths), 1, func(idx, depth int) []sourceRow {
		ref := refs[idx]
		return []sourceRow{{
			label: filePathBase(ref.Name), indent: depth,
			selectable: true, entry: source.RemoteBranchEntry(ref, base),
		}}
	})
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
