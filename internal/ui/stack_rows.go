package ui

import (
	"fmt"
	"sort"
	"strconv"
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
	var other, feature, zooid []*source.StackNode
	for _, node := range model.stack.Nodes {
		if node == nil || node.OrphanPR || node.OrphanWT {
			continue
		}
		switch {
		case strings.HasPrefix(node.Branch, prefixFeature):
			feature = append(feature, node)
		case strings.HasPrefix(node.Branch, prefixZooid):
			zooid = append(zooid, node)
		default:
			other = append(other, node)
		}
	}
	rows := make([]sourceRow, 0, len(model.stack.Nodes)+2)
	for _, node := range other {
		rows = append(rows, model.flattenNode(node, 1, "")...)
	}
	rows = append(rows, model.prefixGroupRows(prefixFeature, feature)...)
	rows = append(rows, model.prefixGroupRows(prefixZooid, zooid)...)
	return rows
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

func (model Model) worktreeChildRows() []sourceRow {
	rows := make([]sourceRow, 0)
	seen := make(map[string]bool)
	var walk func([]*source.StackNode)
	walk = func(nodes []*source.StackNode) {
		for _, node := range nodes {
			if node == nil {
				continue
			}
			if node.OrphanWT && node.WorktreePath != "" {
				if !seen[node.WorktreePath] {
					seen[node.WorktreePath] = true
					label := node.Branch
					if model.sourceFilter == "" ||
						containsFold(label, model.sourceFilter) ||
						containsFold(node.WorktreePath, model.sourceFilter) {
						rows = append(rows, sourceRow{
							label: label, indent: 1, selectable: true,
							entry: source.Entry{
								Kind: source.KindWorktree, ID: node.WorktreePath,
								Label: label, Available: true,
							},
						})
					}
				}
			} else if node.WorktreePath != "" && !seen[node.WorktreePath] {
				seen[node.WorktreePath] = true
				label := node.Branch
				if model.sourceFilter == "" ||
					containsFold(label, model.sourceFilter) ||
					containsFold(node.WorktreePath, model.sourceFilter) {
					rows = append(rows, sourceRow{
						label: label, badges: []badge{{text: "wt", color: badgeMuted}},
						indent: 1, selectable: true,
						entry: source.Entry{
							Kind: source.KindWorktree, ID: node.WorktreePath,
							Label: label, Available: true,
						},
					})
				}
			}
			walk(node.Children)
		}
	}
	walk(model.stack.Nodes)
	return rows
}

func (model Model) prChildRows() []sourceRow {
	type prItem struct {
		id    string
		label string
		info  *source.PRInfo
		head  string
	}
	items := make([]prItem, 0)
	seen := make(map[string]bool)
	var walk func([]*source.StackNode)
	walk = func(nodes []*source.StackNode) {
		for _, node := range nodes {
			if node == nil || node.PR == nil {
				continue
			}
			id := fmt.Sprintf("%d", node.PR.Number)
			if seen[id] {
				walk(node.Children)
				continue
			}
			seen[id] = true
			head := node.PR.Head
			if head == "" && !node.OrphanPR {
				head = node.Branch
			}
			items = append(items, prItem{
				id: id, label: prListLabel(node.PR.Number, head, node.PR.Title),
				info: node.PR, head: head,
			})
			walk(node.Children)
		}
	}
	walk(model.stack.Nodes)
	for _, entry := range model.extraPRs {
		if entry.Kind != source.KindPR || seen[entry.ID] {
			continue
		}
		seen[entry.ID] = true
		head := ""
		title := ""
		num := 0
		if entry.PR != nil {
			head = entry.PR.Head
			title = entry.PR.Title
			num = entry.PR.Number
		}
		if num == 0 {
			num, _ = strconv.Atoi(entry.ID)
		}
		if title == "" {
			title = strings.TrimSpace(strings.TrimPrefix(entry.Label, "#"+entry.ID))
		}
		items = append(items, prItem{
			id: entry.ID, label: prListLabel(num, head, title),
			info: entry.PR, head: head,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		ni, _ := strconv.Atoi(items[i].id)
		nj, _ := strconv.Atoi(items[j].id)
		return ni > nj
	})
	rows := make([]sourceRow, 0, len(items))
	for _, item := range items {
		flags := prFlags(item.info)
		title := ""
		if item.info != nil {
			title = item.info.Title
		}
		if model.sourceFilter != "" &&
			!containsFold(item.label, model.sourceFilter) &&
			!containsFold(item.id, model.sourceFilter) &&
			!containsFold(item.head, model.sourceFilter) &&
			!containsFold(title, model.sourceFilter) &&
			!containsFold(badgesText(flags), model.sourceFilter) {
			continue
		}
		info := item.info
		rows = append(rows, sourceRow{
			label: item.label, badges: flags, indent: 1, selectable: true,
			entry: source.Entry{
				Kind: source.KindPR, ID: item.id, Label: item.label,
				Available: true, PR: info,
			},
		})
	}
	return rows
}

// prListLabel keeps #<nr> and the branch head (project letters + digits) in
// the primary label so narrow columns still show both when truncated.
func prListLabel(number int, head, title string) string {
	head = prHeadDisplay(head)
	switch {
	case head != "":
		return fmt.Sprintf("#%d %s", number, head)
	case title != "":
		return fmt.Sprintf("#%d %s", number, title)
	case number > 0:
		return fmt.Sprintf("#%d", number)
	default:
		return title
	}
}

func prHeadDisplay(head string) string {
	head = strings.TrimPrefix(head, prefixFeature)
	head = strings.TrimPrefix(head, prefixZooid)
	return head
}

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

func (model Model) variantRows(node *source.StackNode, indent int) []sourceRow {
	root := model.stack.Root
	var rows []sourceRow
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
	if node.WorktreePath != "" {
		rows = append(rows, sourceRow{
			label: "worktree changes", indent: indent, selectable: true,
			entry: source.Entry{
				Kind: source.KindWorktree, ID: node.WorktreePath,
				Label: "worktree changes", Available: true,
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
		entry:   source.Entry{Kind: "commits-picker", ID: node.Branch, Label: "commits…", Available: true},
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

func keepAncestors(rows []sourceRow) []sourceRow {
	keep := make([]bool, len(rows))
	for i, row := range rows {
		if row.selectable && (row.entry.Label != "" || row.label != "") {
			if row.entry.Kind != "" || row.expandable || row.selectable {
				keep[i] = true
				// keep ancestors by indent
				indent := row.indent
				for j := i - 1; j >= 0 && indent > 0; j-- {
					if rows[j].indent < indent {
						keep[j] = true
						indent = rows[j].indent
					}
				}
			}
		}
	}
	// Always keep section headers that have kept children
	for i, row := range rows {
		if row.selectable {
			continue
		}
		for j := i + 1; j < len(rows); j++ {
			if rows[j].indent <= row.indent && rows[j].indent == 0 && j > i {
				break
			}
			if keep[j] && rows[j].indent > row.indent {
				keep[i] = true
				break
			}
			if rows[j].indent == 0 && j > i {
				break
			}
		}
	}
	out := make([]sourceRow, 0, len(rows))
	for i, row := range rows {
		if keep[i] {
			out = append(out, row)
		}
	}
	return out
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
