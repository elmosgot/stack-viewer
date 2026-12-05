package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model *Model) syncAllScroll() {
	model.syncEntryScroll()
	model.syncFileScroll()
}

func (model *Model) syncEntryScroll() {
	sourcesH, _ := model.leftSplitHeights()
	visible := paneListRows(sourcesH)
	model.entryScroll = ensureScroll(
		model.entryScroll, model.entryIdx, visible, len(model.filteredEntries()),
	)
}

func (model *Model) syncFileScroll() {
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	rows := buildFileListRows(model.filteredFiles())
	displayIdx := fileListDisplayIndex(rows, model.fileIdx)
	model.fileScroll = ensureScroll(
		model.fileScroll, displayIdx, visible, len(rows),
	)
}

func (model Model) diffLineCount() int {
	return len(diff.CollapseUnchanged(model.diffRows))
}

func (model Model) diffVisibleRows() int {
	return paneListRows(model.bodyHeight())
}

func clampIndex(idx, length int) int {
	if length <= 0 {
		return 0
	}
	if idx < 0 {
		return 0
	}
	if idx >= length {
		return length - 1
	}
	return idx
}

func clampScroll(scroll, total, visible int) int {
	if total <= visible {
		return 0
	}
	maxScroll := total - visible
	if scroll < 0 {
		return 0
	}
	if scroll > maxScroll {
		return maxScroll
	}
	return scroll
}
