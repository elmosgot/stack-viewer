package ui

import (
	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model *Model) expandFilesToViewport() {
	if model.fileFilter != "" {
		return
	}
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	if visible < 1 {
		visible = 1
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	for {
		rows := model.fileListRows()
		if rowsBeforeRootFiles(rows) >= visible {
			return
		}
		key := firstCollapsedFileFolder(rows, model.expanded)
		if key == "" {
			return
		}
		model.expanded[key] = true
	}
}

func firstCollapsedFileFolder(rows []fileListRow, expanded map[string]bool) string {
	for _, row := range rows {
		if !row.expandable {
			continue
		}
		if row.nodeKey == filesUntrackedKey {
			continue
		}
		if expanded == nil || !expanded[row.nodeKey] {
			return row.nodeKey
		}
	}
	return ""
}

// rowsBeforeRootFiles counts list rows until the first depth-0 file (root files
// sit after all folder headers in folders-first order).
func rowsBeforeRootFiles(rows []fileListRow) int {
	for i, row := range rows {
		if row.kind == fileListFile && row.depth == 0 {
			return i
		}
	}
	return len(rows)
}

// expandUntilDisplayedFile opens folders top-down until a nested file row is
// visible (depth > 0). Falls back to any file when the set is root-only.
// Opens the Untracked section only when there are no tracked files; otherwise
// forces it closed so stale expand state cannot satisfy "nested file" early.
func (model *Model) expandUntilDisplayedFile() {
	if model.fileFilter != "" {
		return
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	files := model.filteredFiles()
	trackedOnly := hasTrackedFiles(files)
	if trackedOnly {
		model.expanded[filesUntrackedKey] = false
	} else {
		model.expanded[filesUntrackedKey] = true
	}
	for {
		rows := model.fileListRows()
		if hasNestedFileRow(rows, trackedOnly) {
			return
		}
		key := firstCollapsedFileFolder(rows, model.expanded)
		if key == "" {
			return
		}
		model.expanded[key] = true
	}
}

func hasNestedFileRow(rows []fileListRow, trackedOnly bool) bool {
	for _, row := range rows {
		if row.kind != fileListFile || row.depth <= 0 {
			continue
		}
		if trackedOnly && row.file.Status == source.StatusUntracked {
			continue
		}
		return true
	}
	return false
}

// focusFirstDisplayedFile opens the leading folders and selects the first
// nested tracked file in display order (folders-first). Root files are used
// only when the set has no nested paths. Untracked is used only when there are
// no tracked files.
func (model *Model) focusFirstDisplayedFile() {
	files := model.filteredFiles()
	trackedOnly := hasTrackedFiles(files)
	model.expandUntilDisplayedFile()
	model.expandFilesToViewport()
	rows := model.fileListRows()
	if i, ok := firstNestedFileRow(rows, trackedOnly); ok {
		model.fileIdx = rows[i].fileIdx
		model.fileRowIdx = i
		return
	}
	for i, row := range rows {
		if row.kind != fileListFile {
			continue
		}
		if trackedOnly && row.file.Status == source.StatusUntracked {
			continue
		}
		model.fileIdx = row.fileIdx
		model.fileRowIdx = i
		return
	}
	model.fileIdx = 0
	model.fileRowIdx = firstFileListRow(rows)
}

func firstNestedFileRow(rows []fileListRow, trackedOnly bool) (int, bool) {
	for i, row := range rows {
		if row.kind != fileListFile || row.depth <= 0 {
			continue
		}
		if trackedOnly && row.file.Status == source.StatusUntracked {
			continue
		}
		return i, true
	}
	return -1, false
}
