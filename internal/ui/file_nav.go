package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) onHorizNavKey(dir int) (tea.Model, tea.Cmd, bool) {
	switch model.focus {
	case focusSources:
		if dir > 0 {
			next, cmd := model.toggleExpand()
			return next, cmd, true
		}
		next, cmd := model.collapseOrParent()
		return next, cmd, true
	case focusFiles:
		if dir > 0 {
			next, cmd := model.toggleFileExpand()
			return next, cmd, true
		}
		next, cmd := model.collapseFileOrParent()
		return next, cmd, true
	case focusDiff:
		next, cmd := model.onColScrollKey(dir)
		return next, cmd, true
	default:
		return model, nil, true
	}
}

func (model Model) moveFile(delta int) (tea.Model, tea.Cmd) {
	rows := model.fileListRows()
	if len(rows) == 0 {
		return model, nil
	}
	next := clampIndex(model.fileRowIdx+delta, len(rows))
	if next == model.fileRowIdx {
		return model, nil
	}
	return model.focusFileListRow(next)
}

func (model Model) focusFileListRow(idx int) (tea.Model, tea.Cmd) {
	rows := model.fileListRows()
	if idx < 0 || idx >= len(rows) {
		return model, nil
	}
	model.fileRowIdx = idx
	model.syncFileScroll()
	row := rows[idx]
	if row.kind != fileListFile {
		return model, nil
	}
	if row.fileIdx == model.fileIdx && (len(model.diffRows) > 0 || model.diffStub != "") {
		return model, nil
	}
	model.fileIdx = row.fileIdx
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.loading = true
	return model.loadSelectedDiff()
}

func (model Model) toggleFileExpand() (tea.Model, tea.Cmd) {
	rows := model.fileListRows()
	if model.fileRowIdx < 0 || model.fileRowIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.fileRowIdx]
	if !row.expandable || row.nodeKey == "" {
		return model, nil
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.expanded[row.nodeKey] = !model.expanded[row.nodeKey]
	model.syncFileScroll()
	return model, nil
}

func (model Model) collapseFileOrParent() (tea.Model, tea.Cmd) {
	rows := model.fileListRows()
	if model.fileRowIdx < 0 || model.fileRowIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.fileRowIdx]
	if row.expandable && model.expanded[row.nodeKey] {
		model.expanded[row.nodeKey] = false
		model.syncFileScroll()
		return model, nil
	}
	depth := row.depth
	for i := model.fileRowIdx - 1; i >= 0; i-- {
		if rows[i].depth < depth && rows[i].expandable {
			model.fileRowIdx = i
			model.syncFileScroll()
			return model, nil
		}
	}
	return model, nil
}

func revealFilePath(model *Model, path string) {
	if path == "" {
		return
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	revealPathPrefixes(model, filesTrackedScope, path)
}

func revealUntrackedFilePath(model *Model, path string) {
	if path == "" {
		return
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	model.expanded[filesUntrackedKey] = true
	revealPathPrefixes(model, filesUntrackedScope, path)
}

func (model *Model) revealAndFocusFile(fileIdx int) {
	files := model.filteredFiles()
	if fileIdx < 0 || fileIdx >= len(files) {
		model.fileRowIdx = firstFileListRow(model.fileListRows())
		return
	}
	file := files[fileIdx]
	if file.Status == source.StatusUntracked {
		revealUntrackedFilePath(model, file.Path)
	} else {
		revealFilePath(model, file.Path)
	}
	rows := model.fileListRows()
	model.fileRowIdx = syncFileRowToFileIdx(rows, fileIdx)
}
