package ui

import (
	"strings"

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
	fileIdx int
	file    source.FileInfo
}

func buildFileListRows(files []source.FileInfo) []fileListRow {
	rows := make([]fileListRow, 0, len(files)*2)
	prevDir := ""
	havePrev := false
	for i, file := range files {
		dir, _ := splitFilePath(file.Path)
		if dir != "" && (!havePrev || dir != prevDir) {
			rows = append(rows, fileListRow{kind: fileListDir, dir: dir})
		}
		rows = append(rows, fileListRow{
			kind: fileListFile, fileIdx: i, file: file,
		})
		prevDir = dir
		havePrev = true
	}
	return rows
}

func splitFilePath(path string) (dir, base string) {
	path = strings.ReplaceAll(path, "\\", "/")
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}

func fileListDisplayIndex(rows []fileListRow, fileIdx int) int {
	for i, row := range rows {
		if row.kind == fileListFile && row.fileIdx == fileIdx {
			return i
		}
	}
	return 0
}

func filePathBase(path string) string {
	_, base := splitFilePath(path)
	return base
}
