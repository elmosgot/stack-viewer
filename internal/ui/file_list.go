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
