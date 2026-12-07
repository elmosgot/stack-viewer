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
	kind    fileListKind
	dir     string
	depth   int
	fileIdx int
	file    source.FileInfo
}

func buildFileListRows(files []source.FileInfo) []fileListRow {
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	grouped := buildPathListRows(paths)
	rows := make([]fileListRow, 0, len(grouped))
	for _, item := range grouped {
		switch item.kind {
		case pathListDir:
			rows = append(rows, fileListRow{
				kind: fileListDir, dir: item.dir, depth: item.depth,
			})
		default:
			rows = append(rows, fileListRow{
				kind: fileListFile, depth: item.depth,
				fileIdx: item.pathIdx, file: files[item.pathIdx],
			})
		}
	}
	return rows
}

func fileListDisplayIndex(rows []fileListRow, fileIdx int) int {
	for i, row := range rows {
		if row.kind == fileListFile && row.fileIdx == fileIdx {
			return i
		}
	}
	return 0
}
