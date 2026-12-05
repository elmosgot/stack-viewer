package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) afterSourceFilterChange() (tea.Model, tea.Cmd) {
	entries := model.filteredEntries()
	prev := model.selectedEntry()
	model.entryIdx = indexOfEntry(entries, prev)
	if model.entryIdx < 0 {
		model.entryIdx = firstAvailable(entries)
	}
	model.syncEntryScroll()
	if model.entryIdx < 0 {
		model.files = nil
		model.diffRows = nil
		model.diffStub = ""
		model.changeBlockIdx = -1
		model.status = "no matches"
		return model, nil
	}
	entry := entries[model.entryIdx]
	if prev.Label == entry.Label && prev.Kind == entry.Kind && len(model.files) > 0 {
		return model, nil
	}
	model.fileIdx = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.clearDiffFind()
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

func (model Model) afterFileFilterChange() (tea.Model, tea.Cmd) {
	files := model.filteredFiles()
	prev := model.selectedFile()
	model.fileIdx = indexOfFile(files, prev)
	if model.fileIdx < 0 && len(files) > 0 {
		model.fileIdx = 0
	}
	if len(files) == 0 {
		model.fileIdx = 0
		model.diffRows = nil
		model.diffStub = ""
		model.changeBlockIdx = -1
		model.clearDiffFind()
		model.status = "no matches"
		model.syncFileScroll()
		return model, nil
	}
	model.syncFileScroll()
	if prev.Path == files[model.fileIdx].Path && len(model.diffRows) > 0 {
		return model, nil
	}
	model.clearDiffFind()
	model.loading = true
	model.status = ""
	return model.loadSelectedDiff()
}

func (model Model) selectedEntry() source.Entry {
	entries := model.filteredEntries()
	if model.entryIdx < 0 || model.entryIdx >= len(entries) {
		return source.Entry{}
	}
	return entries[model.entryIdx]
}

func (model Model) selectedFile() source.FileInfo {
	files := model.filteredFiles()
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return source.FileInfo{}
	}
	return files[model.fileIdx]
}

func indexOfEntry(entries []source.Entry, target source.Entry) int {
	if target.Label == "" && target.Kind == "" {
		return -1
	}
	for i, entry := range entries {
		if entry.Label == target.Label && entry.Kind == target.Kind {
			return i
		}
	}
	return -1
}

func indexOfFile(files []source.FileInfo, target source.FileInfo) int {
	if target.Path == "" {
		return -1
	}
	for i, file := range files {
		if file.Path == target.Path {
			return i
		}
	}
	return -1
}
