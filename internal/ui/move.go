package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) move(delta int) (tea.Model, tea.Cmd) {
	switch model.focus {
	case focusSources:
		return model.moveEntry(delta)
	case focusFiles:
		return model.moveFile(delta)
	default:
		return model.scrollDiff(delta), nil
	}
}

func (model Model) moveEntry(delta int) (tea.Model, tea.Cmd) {
	rows := model.sourceRows()
	if len(rows) == 0 {
		return model, nil
	}
	next := nextSelectableRow(rows, model.entryIdx, delta)
	if next == model.entryIdx {
		return model, nil
	}
	model.entryIdx = next
	model.fileIdx = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.fileFilter = ""
	model.expandUnchanged = false
	model.clearDiffFind()
	model.clearMoveStack()
	model.syncAllScroll()
	entry := rows[next].entry
	if entry.Kind == kindCommitsPick {
		return model.openCommitPicker(entry.ID)
	}
	if !entry.Available {
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		model.status = entry.Reason
		return model, nil
	}
	model.changeBlockIdx = -1
	model.loading = true
	return model, loadFilesCmd(model.repo, entry)
}

func (model Model) moveFile(delta int) (tea.Model, tea.Cmd) {
	files := model.filteredFiles()
	if len(files) == 0 {
		return model, nil
	}
	next := clampIndex(model.fileIdx+delta, len(files))
	if next == model.fileIdx {
		return model, nil
	}
	model.fileIdx = next
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.syncFileScroll()
	model.loading = true
	return model.loadSelectedDiff()
}

func (model Model) toggleExpand() (tea.Model, tea.Cmd) {
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.entryIdx]
	if !row.expandable || row.nodeKey == "" {
		return model, nil
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.expanded[row.nodeKey] = !model.expanded[row.nodeKey]
	model.syncEntryScroll()
	return model, nil
}

func (model Model) collapseOrParent() (tea.Model, tea.Cmd) {
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.entryIdx]
	if row.expandable && model.expanded[row.nodeKey] {
		model.expanded[row.nodeKey] = false
		model.syncEntryScroll()
		return model, nil
	}
	// move to parent indent
	indent := row.indent
	for i := model.entryIdx - 1; i >= 0; i-- {
		if rows[i].indent < indent && rows[i].selectable {
			model.entryIdx = i
			model.syncEntryScroll()
			return model.loadRowEntry(rows[i])
		}
	}
	return model, nil
}

func (model Model) loadRowEntry(row sourceRow) (tea.Model, tea.Cmd) {
	entry := row.entry
	if entry.Kind == kindCommitsPick {
		return model.openCommitPicker(entry.ID)
	}
	if entry.Kind == "" {
		return model, nil
	}
	if !entry.Available {
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		model.status = entry.Reason
		return model, nil
	}
	model.fileIdx = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.clearMoveStack()
	model.loading = true
	return model, loadFilesCmd(model.repo, entry)
}

// ensure source import used when KindCommits referenced elsewhere
var _ = source.KindWorking
