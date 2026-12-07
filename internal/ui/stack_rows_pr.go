package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type prItem struct {
	id    string
	label string
	info  *source.PRInfo
	head  string
}

func (model Model) prChildRows() []sourceRow {
	items := model.collectPRItems()
	sort.Slice(items, func(i, j int) bool {
		ni, _ := strconv.Atoi(items[i].id)
		nj, _ := strconv.Atoi(items[j].id)
		return ni > nj
	})
	rows := make([]sourceRow, 0, len(items))
	for _, item := range items {
		if !model.prMatchesFilter(item) {
			continue
		}
		rows = append(rows, sourceRow{
			label: item.label, badges: prFlags(item.info), indent: 1, selectable: true,
			entry: source.Entry{
				Kind: source.KindPR, ID: item.id, Label: item.label,
				Available: true, PR: item.info,
			},
		})
	}
	return rows
}

func (model Model) collectPRItems() []prItem {
	items := make([]prItem, 0)
	seen := make(map[string]bool)
	var walk func([]*source.StackNode)
	walk = func(nodes []*source.StackNode) {
		for _, node := range nodes {
			if node == nil || node.PR == nil {
				continue
			}
			id := fmt.Sprintf("%d", node.PR.Number)
			if !seen[id] {
				seen[id] = true
				head := node.PR.Head
				if head == "" && !node.OrphanPR {
					head = node.Branch
				}
				items = append(items, prItem{
					id: id, label: prListLabel(node.PR.Number, head, node.PR.Title),
					info: node.PR, head: head,
				})
			}
			walk(node.Children)
		}
	}
	walk(model.stack.Nodes)
	for _, entry := range model.extraPRs {
		if entry.Kind != source.KindPR || seen[entry.ID] {
			continue
		}
		seen[entry.ID] = true
		items = append(items, prItemFromEntry(entry))
	}
	return items
}

func prItemFromEntry(entry source.Entry) prItem {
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
	return prItem{
		id: entry.ID, label: prListLabel(num, head, title),
		info: entry.PR, head: head,
	}
}

func (model Model) prMatchesFilter(item prItem) bool {
	if model.sourceFilter == "" {
		return true
	}
	title := ""
	if item.info != nil {
		title = item.info.Title
	}
	return containsFold(item.label, model.sourceFilter) ||
		containsFold(item.id, model.sourceFilter) ||
		containsFold(item.head, model.sourceFilter) ||
		containsFold(title, model.sourceFilter) ||
		containsFold(badgesText(prFlags(item.info)), model.sourceFilter)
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
