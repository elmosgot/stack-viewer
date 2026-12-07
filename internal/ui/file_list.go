package ui

import (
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
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	return emitFilePathRows(buildPathListRows(paths), files, expanded, forceOpen)
}

func emitFilePathRows(
	grouped []pathListRow,
	files []source.FileInfo,
	expanded map[string]bool,
	forceOpen bool,
) []fileListRow {
	rows := make([]fileListRow, 0, len(grouped))
	for i := 0; i < len(grouped); {
		item := grouped[i]
		if item.kind == pathListLeaf {
			rows = append(rows, fileListRow{
				kind: fileListFile, depth: item.depth,
				fileIdx: item.pathIdx, file: files[item.pathIdx],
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
			rows = append(rows, emitFilePathRows(grouped[i+1:j], files, expanded, forceOpen)...)
		}
		i = j
	}
	return rows
}

func (model Model) fileListRows() []fileListRow {
	return buildFileListRows(model.filteredFiles(), model.expanded, model.fileFilter != "")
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
