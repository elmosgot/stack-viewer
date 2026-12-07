package ui

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) submitGotoPR() (tea.Model, tea.Cmd) {
	model.gotoActive = false
	model.gotoPR = false
	number := model.gotoInput
	model.gotoInput = ""
	n, err := strconv.Atoi(number)
	if err != nil || n < 1 {
		model.status = "invalid PR number"
		return model, nil
	}
	id := strconv.Itoa(n)
	if entry, ok := findPRInStack(model, id); ok {
		return model.selectPREntry(entry)
	}
	model.loading = true
	model.status = ""
	return model, fetchPREntryCmd(model.repo, id)
}

func fetchPREntryCmd(repo, number string) tea.Cmd {
	return func() tea.Msg {
		entry, err := source.FetchPREntry(repo, number)
		return gotoPRMsg{entry: entry, err: err}
	}
}

func (model Model) onGotoPR(msg gotoPRMsg) (tea.Model, tea.Cmd) {
	model.loading = false
	if msg.err != nil {
		model.status = msg.err.Error()
		return model, nil
	}
	model.upsertPREntry(msg.entry)
	return model.selectPREntry(msg.entry)
}

func (model *Model) upsertPREntry(entry source.Entry) {
	out := make([]source.Entry, 0, len(model.extraPRs)+1)
	replaced := false
	for _, existing := range model.extraPRs {
		if existing.ID == entry.ID {
			out = append(out, entry)
			replaced = true
			continue
		}
		out = append(out, existing)
	}
	if !replaced {
		out = append(out, entry)
	}
	model.extraPRs = out
}

func (model Model) selectPREntry(entry source.Entry) (tea.Model, tea.Cmd) {
	model.sourceFilter = ""
	model.fileFilter = ""
	model.clearDiffFind()
	model.focus = focusSources
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	// Every PR lives under the pull requests section.
	model.expanded[prsGroupKey] = true
	rows := model.sourceRows()
	model.entryIdx = indexOfSourceRow(rows, entry)
	if model.entryIdx < 0 {
		model.status = "PR not in list"
		return model, nil
	}
	model.fileIdx = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.syncAllScroll()
	model.loading = true
	model.status = ""
	return model, loadFilesCmd(model.repo, entry)
}

func findPRInStack(model Model, id string) (source.Entry, bool) {
	for _, entry := range model.extraPRs {
		if entry.Kind == source.KindPR && entry.ID == id {
			return entry, true
		}
	}
	var walk func(nodes []*source.StackNode) (source.Entry, bool)
	walk = func(nodes []*source.StackNode) (source.Entry, bool) {
		for _, node := range nodes {
			if node.PR != nil && strconv.Itoa(node.PR.Number) == id {
				head := node.PR.Head
				if head == "" && !node.OrphanPR {
					head = node.Branch
				}
				return source.Entry{
					Kind: source.KindPR, ID: id,
					Label:     prListLabel(node.PR.Number, head, node.PR.Title),
					Available: true, PR: node.PR,
				}, true
			}
			if entry, ok := walk(node.Children); ok {
				return entry, true
			}
		}
		return source.Entry{}, false
	}
	return walk(model.stack.Nodes)
}
