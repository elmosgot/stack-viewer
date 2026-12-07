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

const (
	filesUntrackedKey   = "group:files:untracked"
	filesUntrackedLabel = "untracked"
	filesTrackedScope   = "files"
	filesUntrackedScope = "files:untracked"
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
	tracked, untracked := partitionFileIndexes(files)
	rows := buildPathOrderedFileRows(files, tracked, expanded, forceOpen, filesTrackedScope, 0)
	if len(untracked) == 0 {
		return rows
	}
	header := fileListRow{
		kind: fileListDir, dir: filesUntrackedLabel, full: filesUntrackedLabel,
		depth: 0, nodeKey: filesUntrackedKey, expandable: true,
	}
	rows = append(rows, header)
	open := forceOpen || (expanded != nil && expanded[filesUntrackedKey])
	if open {
		rows = append(rows, buildPathOrderedFileRows(
			files, untracked, expanded, forceOpen, filesUntrackedScope, 1,
		)...)
	}
	return rows
}

func partitionFileIndexes(files []source.FileInfo) (tracked, untracked []int) {
	tracked = make([]int, 0, len(files))
	untracked = make([]int, 0)
	for i, file := range files {
		if file.Status == source.StatusUntracked {
			untracked = append(untracked, i)
			continue
		}
		tracked = append(tracked, i)
	}
	return tracked, untracked
}

func buildPathOrderedFileRows(
	files []source.FileInfo,
	indexes []int,
	expanded map[string]bool,
	forceOpen bool,
	scope string,
	depthOffset int,
) []fileListRow {
	if len(indexes) == 0 {
		return nil
	}
	order := append([]int(nil), indexes...)
	sort.SliceStable(order, func(i, j int) bool {
		return lessPathFoldersFirst(files[order[i]].Path, files[order[j]].Path)
	})
	paths := make([]string, len(order))
	for i, idx := range order {
		paths[i] = files[idx].Path
	}
	return emitFilePathRows(buildPathListRows(paths), files, order, expanded, forceOpen, scope, depthOffset)
}

func emitFilePathRows(
	grouped []pathListRow,
	files []source.FileInfo,
	order []int,
	expanded map[string]bool,
	forceOpen bool,
	scope string,
	depthOffset int,
) []fileListRow {
	rows := make([]fileListRow, 0, len(grouped))
	for i := 0; i < len(grouped); {
		item := grouped[i]
		if item.kind == pathListLeaf {
			fileIdx := order[item.pathIdx]
			rows = append(rows, fileListRow{
				kind: fileListFile, depth: item.depth + depthOffset,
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
		key := pathGroupKey(scope, item.full)
		header := fileListRow{
			kind: fileListDir, dir: item.dir, full: item.full,
			depth: item.depth + depthOffset, nodeKey: key, expandable: true,
		}
		rows = append(rows, header)
		open := forceOpen || (expanded != nil && expanded[key])
		if open {
			rows = append(rows, emitFilePathRows(
				grouped[i+1:j], files, order, expanded, forceOpen, scope, depthOffset,
			)...)
		}
		i = j
	}
	return rows
}

func (model Model) fileListRows() []fileListRow {
	return buildFileListRows(model.filteredFiles(), model.expanded, model.fileFilter != "")
}

func hasTrackedFiles(files []source.FileInfo) bool {
	for _, file := range files {
		if file.Status != source.StatusUntracked {
			return true
		}
	}
	return false
}

// expandFilesToViewport opens collapsed folders top-down until the file list
// fills the Files pane (or everything is expanded). Root-level files are
// ignored when measuring fill so folders still open when many root files exist.
// The Untracked section is never opened just to fill the viewport.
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

// fileDisplayOrder returns filtered fileIdx values in folders-first list order
// (tracked first, then untracked).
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
