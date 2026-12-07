package ui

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
