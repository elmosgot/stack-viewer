package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) jumpLinked() (tea.Model, tea.Cmd) {
	if model.focus != focusSources {
		return model, nil
	}
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.entryIdx]
	switch {
	case row.entry.Kind == source.KindPR:
		return model.jumpPRToBranch(row.entry)
	case row.nodeKey != "" && !strings.HasPrefix(row.nodeKey, "group:"):
		return model.jumpBranchToPR(row.nodeKey)
	case row.entry.Kind == source.KindBranch:
		return model.jumpBranchToPR(row.entry.ID)
	default:
		model.status = "no linked PR"
		return model, nil
	}
}

func (model Model) jumpBranchToPR(branch string) (tea.Model, tea.Cmd) {
	node := findStackNode(model.stack.Nodes, branch)
	if node == nil || node.PR == nil {
		model.status = "no linked PR"
		return model, nil
	}
	id := strconv.Itoa(node.PR.Number)
	head := node.PR.Head
	if head == "" {
		head = node.Branch
	}
	entry := source.Entry{
		Kind: source.KindPR, ID: id,
		Label:     prListLabel(node.PR.Number, head, node.PR.Title),
		Available: true, PR: node.PR,
	}
	return model.selectPREntry(entry)
}

func (model Model) jumpPRToBranch(entry source.Entry) (tea.Model, tea.Cmd) {
	head := ""
	if entry.PR != nil {
		head = entry.PR.Head
	}
	if head == "" {
		model.status = "no linked branch"
		return model, nil
	}
	if findStackNode(model.stack.Nodes, head) != nil {
		return model.selectBranchRow(head)
	}
	if remote, ref, ok := findRemoteRef(model.stack.Remotes, head); ok {
		return model.selectRemoteRef(remote, ref)
	}
	model.status = "no linked branch"
	return model, nil
}

func (model Model) selectBranchRow(branch string) (tea.Model, tea.Cmd) {
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.sourceFilter = ""
	revealBranch(&model, branch)
	rows := model.sourceRows()
	idx := indexOfNodeKey(rows, branch)
	if idx < 0 {
		model.status = "branch not in list"
		return model, nil
	}
	model.entryIdx = idx
	model.focus = focusSources
	model.syncEntryScroll()
	return model.loadRowEntry(rows[idx])
}

func (model Model) selectRemoteRef(remote string, ref source.RemoteRef) (tea.Model, tea.Cmd) {
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.sourceFilter = ""
	revealRemoteRef(&model, remote, ref.Name)
	rows := model.sourceRows()
	idx := indexOfEntryID(rows, source.KindBranch, ref.Ref)
	if idx < 0 {
		model.status = "branch not in list"
		return model, nil
	}
	model.entryIdx = idx
	model.focus = focusSources
	model.syncEntryScroll()
	return model.loadRowEntry(rows[idx])
}

func revealBranch(model *Model, branch string) {
	model.expanded[branchesGroupKey] = true
	top := topLevelAncestor(model.stack.Nodes, branch)
	if top == "" {
		top = branch
	}
	switch {
	case strings.HasPrefix(top, prefixFeature):
		model.expanded[prefixGroupKey("branches", prefixFeature)] = true
	case strings.HasPrefix(top, prefixZooid):
		model.expanded[prefixGroupKey("branches", prefixZooid)] = true
	}
}

func revealRemoteRef(model *Model, remote, name string) {
	model.expanded[remoteGroupKey(remote)] = true
	switch {
	case strings.HasPrefix(name, prefixFeature):
		model.expanded[prefixGroupKey("remote:"+remote, prefixFeature)] = true
	case strings.HasPrefix(name, prefixZooid):
		model.expanded[prefixGroupKey("remote:"+remote, prefixZooid)] = true
	}
}

func topLevelAncestor(nodes []*source.StackNode, name string) string {
	for _, node := range nodes {
		if node == nil || node.OrphanPR || node.OrphanWT {
			continue
		}
		if node.Branch == name || findStackNode(node.Children, name) != nil {
			return node.Branch
		}
	}
	return ""
}

func findRemoteRef(groups []source.RemoteGroup, head string) (remote string, ref source.RemoteRef, ok bool) {
	for _, group := range groups {
		for _, r := range group.Refs {
			if r.Name == head {
				return group.Name, r, true
			}
		}
	}
	return "", source.RemoteRef{}, false
}

func indexOfNodeKey(rows []sourceRow, key string) int {
	for i, row := range rows {
		if row.nodeKey == key && row.expandable {
			return i
		}
	}
	for i, row := range rows {
		if row.nodeKey == key {
			return i
		}
	}
	return -1
}

func indexOfEntryID(rows []sourceRow, kind source.Kind, id string) int {
	for i, row := range rows {
		if row.selectable && row.entry.Kind == kind && row.entry.ID == id {
			return i
		}
	}
	return -1
}
