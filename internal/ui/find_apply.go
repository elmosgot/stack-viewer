package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) afterSourceFilterChange() (tea.Model, tea.Cmd) {
	prev := model.selectedEntry()
	rows := model.sourceRows()
	model.entryIdx = indexOfSourceRow(rows, prev)
	if model.entryIdx < 0 {
		model.entryIdx = firstSelectableRow(rows)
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
	entry := rows[model.entryIdx].entry
	if prev.Label == entry.Label && prev.Kind == entry.Kind && len(model.files) > 0 {
		return model, nil
	}
	return model.loadRowEntry(rows[model.entryIdx])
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
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return source.Entry{}
	}
	return rows[model.entryIdx].entry
}

func (model Model) selectedFile() source.FileInfo {
	files := model.filteredFiles()
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return source.FileInfo{}
	}
	return files[model.fileIdx]
}

func indexOfSourceRow(rows []sourceRow, target source.Entry) int {
	if target.Label == "" && target.Kind == "" {
		return -1
	}
	for i, row := range rows {
		if !row.selectable {
			continue
		}
		if row.entry.Label == target.Label && row.entry.Kind == target.Kind && row.entry.ID == target.ID {
			return i
		}
	}
	// PR rows rebuild their display label from head; match by kind+id.
	if target.Kind != "" && target.ID != "" {
		for i, row := range rows {
			if row.selectable && row.entry.Kind == target.Kind && row.entry.ID == target.ID {
				return i
			}
		}
	}
	return -1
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
