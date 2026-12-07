package ui

import (
	"sort"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type fileListKind int

const (
	fileListDir fileListKind = iota
	fileListFile
)

type fileListRow struct {
	kind       fileListKind
	dir        string // relative label for headers
	full       string // absolute dir path for expand keys
	depth      int
	fileIdx    int
	file       source.FileInfo
	nodeKey    string
	expandable bool
}

func buildFileListRows(files []source.FileInfo, expanded map[string]bool, forceOpen bool) []fileListRow {
	order := make([]int, len(files))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return lessPathFoldersFirst(files[order[i]].Path, files[order[j]].Path)
	})
	paths := make([]string, len(order))
	for i, idx := range order {
		paths[i] = files[idx].Path
	}
	return emitFilePathRows(buildPathListRows(paths), files, order, expanded, forceOpen)
}

func emitFilePathRows(
	grouped []pathListRow,
	files []source.FileInfo,
	order []int,
	expanded map[string]bool,
	forceOpen bool,
) []fileListRow {
	rows := make([]fileListRow, 0, len(grouped))
	for i := 0; i < len(grouped); {
		item := grouped[i]
		if item.kind == pathListLeaf {
			fileIdx := order[item.pathIdx]
			rows = append(rows, fileListRow{
				kind: fileListFile, depth: item.depth,
				fileIdx: fileIdx, file: files[fileIdx],
			})
			i++
			continue
		}
		if item.dir == "" {
			i++
			continue
		}
		j := i + 1
		for j < len(grouped) && grouped[j].depth > item.depth {
			j++
		}
		key := pathGroupKey("files", item.full)
		header := fileListRow{
			kind: fileListDir, dir: item.dir, full: item.full,
			depth: item.depth, nodeKey: key, expandable: true,
		}
		rows = append(rows, header)
		open := forceOpen || (expanded != nil && expanded[key])
		if open {
			rows = append(rows, emitFilePathRows(grouped[i+1:j], files, order, expanded, forceOpen)...)
		}
		i = j
	}
	return rows
}

func (model Model) fileListRows() []fileListRow {
	return buildFileListRows(model.filteredFiles(), model.expanded, model.fileFilter != "")
}

// expandFilesToViewport opens collapsed folders top-down until the file list
// fills the Files pane (or everything is expanded). Root-level files are
// ignored when measuring fill so folders still open when many root files exist.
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
		if row.expandable && (expanded == nil || !expanded[row.nodeKey]) {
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
func (model *Model) expandUntilDisplayedFile() {
	if model.fileFilter != "" {
		return
	}
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	for {
		rows := model.fileListRows()
		if hasNestedFileRow(rows) {
			return
		}
		key := firstCollapsedFileFolder(rows, model.expanded)
		if key == "" {
			return
		}
		model.expanded[key] = true
	}
}

func hasNestedFileRow(rows []fileListRow) bool {
	for _, row := range rows {
		if row.kind == fileListFile && row.depth > 0 {
			return true
		}
	}
	return false
}

// focusFirstDisplayedFile opens the leading folders and selects the first
// nested file in display order (folders-first). Root files are used only when
// the set has no nested paths.
func (model *Model) focusFirstDisplayedFile() {
	model.expandUntilDisplayedFile()
	model.expandFilesToViewport()
	rows := model.fileListRows()
	if i, ok := firstNestedFileRow(rows); ok {
		model.fileIdx = rows[i].fileIdx
		model.fileRowIdx = i
		return
	}
	for i, row := range rows {
		if row.kind == fileListFile {
			model.fileIdx = row.fileIdx
			model.fileRowIdx = i
			return
		}
	}
	model.fileIdx = 0
	model.fileRowIdx = firstFileListRow(rows)
}

func firstNestedFileRow(rows []fileListRow) (int, bool) {
	for i, row := range rows {
		if row.kind == fileListFile && row.depth > 0 {
			return i, true
		}
	}
	return -1, false
}

// fileDisplayOrder returns filtered fileIdx values in folders-first list order.
func (model Model) fileDisplayOrder() []int {
	files := model.filteredFiles()
	rows := buildFileListRows(files, nil, true)
	order := make([]int, 0, len(files))
	for _, row := range rows {
		if row.kind == fileListFile {
			order = append(order, row.fileIdx)
		}
	}
	return order
}

// fileDisplayPos returns 0-based position of fileIdx in folders-first order,
// or -1 if missing.
func fileDisplayPos(order []int, fileIdx int) int {
	for i, idx := range order {
		if idx == fileIdx {
			return i
		}
	}
	return -1
}

func fileListDisplayIndex(rows []fileListRow, fileIdx int) int {
	for i, row := range rows {
		if row.kind == fileListFile && row.fileIdx == fileIdx {
			return i
		}
	}
	return 0
}

func firstFileListRow(rows []fileListRow) int {
	if len(rows) == 0 {
		return -1
	}
	return 0
}

func syncFileRowToFileIdx(rows []fileListRow, fileIdx int) int {
	idx := fileListDisplayIndex(rows, fileIdx)
	if idx >= 0 && idx < len(rows) && rows[idx].kind == fileListFile && rows[idx].fileIdx == fileIdx {
		return idx
	}
	return firstFileListRow(rows)
}
