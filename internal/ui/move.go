package ui

import tea "github.com/charmbracelet/bubbletea"

func (model Model) setGroup(group sourceGroup) (tea.Model, tea.Cmd) {
	model.group = group
	model.focus = focusSources
	model.fileIdx = 0
	model.fileScroll = 0
	model.entryScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.sourceFilter = ""
	model.fileFilter = ""
	model.expandUnchanged = false
	model.clearDiffFind()
	model.clearMoveStack()
	model.findActive = false
	model.findInput = ""
	entries := model.filteredEntries()
	model.entryIdx = firstAvailable(entries)
	model.syncAllScroll()
	if model.entryIdx < 0 {
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		model.status = "no sources in " + group.title()
		return model, nil
	}
	entry := entries[model.entryIdx]
	if !entry.Available {
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		model.status = entry.Reason
		return model, nil
	}
	model.loading = true
	model.status = ""
	return model, loadFilesCmd(model.repo, entry)
}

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
	entries := model.filteredEntries()
	if len(entries) == 0 {
		return model, nil
	}
	next := clampIndex(model.entryIdx+delta, len(entries))
	if next == model.entryIdx {
		return model, nil
	}
	model.entryIdx = next
	model.fileIdx = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.fileFilter = ""
	model.expandUnchanged = false
	model.clearDiffFind()
	model.clearMoveStack()
	model.syncAllScroll()
	entry := entries[next]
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
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.syncFileScroll()
	model.loading = true
	return model.loadSelectedDiff()
}
