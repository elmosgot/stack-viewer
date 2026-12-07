package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (model Model) renderLeft(width, height int) string {
	sourcesH, filesH := model.leftSplitHeights()
	_ = height
	sources := model.renderSources(width, sourcesH)
	files := model.renderFiles(width, filesH)
	return lipgloss.JoinVertical(lipgloss.Left, sources, files)
}

func (model Model) renderSources(width, height int) string {
	if model.commitPicker != nil {
		return model.renderCommitPicker(width, height)
	}
	if !model.stackLoaded {
		msg := model.loadingLabel()
		style := mutedStyle
		if model.errMsg != "" {
			msg = model.errMsg
			style = errStyle
		}
		return wrapPane("Sources", []string{style.Render(msg)}, width, height, model.focus == focusSources)
	}
	visibleRows := paneListRows(height)
	innerW := paneInnerWidth(width)
	rows := model.sourceRows()
	window := windowSlice(rows, model.entryScroll, visibleRows)
	lines := make([]string, 0, len(window))
	for i, row := range window {
		absIdx := model.entryScroll + i
		label := strings.Repeat("  ", row.indent) + row.label
		if row.selectable && !row.entry.Available && row.entry.Reason != "" {
			label += " · unavailable"
		}
		state := rowNormal
		if absIdx == model.entryIdx && row.selectable {
			if model.focus == focusSources {
				state = rowFocused
			} else {
				state = rowSelected
			}
		}
		line := sourceListLine(state, label, row.badges, innerW)
		if !row.selectable || (!row.entry.Available && state == rowNormal) {
			line = mutedStyle.Render(line)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		msg := "(no sources)"
		if model.sourceFilter != "" {
			msg = "(no matches)"
		}
		lines = []string{mutedStyle.Render(msg)}
	}
	return wrapPane("Sources", lines, width, height, model.focus == focusSources)
}

func (model Model) renderFiles(width, height int) string {
	visibleRows := paneListRows(height)
	innerW := paneInnerWidth(width) - 2
	if innerW < 4 {
		innerW = 4
	}
	rows := model.fileListRows()
	window := windowSlice(rows, model.fileScroll, visibleRows)
	lines := make([]string, 0, len(window))
	for i, row := range window {
		lines = append(lines, model.renderFileListRow(row, model.fileScroll+i, innerW))
	}
	if len(lines) == 0 {
		msg := "(no changed files)"
		if model.fileFilter != "" {
			msg = "(no matches)"
		}
		lines = []string{mutedStyle.Render(msg)}
	}
	title := model.filesPaneTitle(paneInnerWidth(width))
	return wrapPane(title, lines, width, height, model.focus == focusFiles)
}

func (model Model) renderFileListRow(row fileListRow, absIdx, innerW int) string {
	indent := strings.Repeat("  ", row.depth)
	budget := innerW - len(indent)
	if budget < 4 {
		budget = 4
	}
	state := rowNormal
	if absIdx == model.fileRowIdx {
		if model.focus == focusFiles {
			state = rowFocused
		} else {
			state = rowSelected
		}
	}
	if row.kind == fileListDir {
		line := indent + listLine(state, shortenPath(row.dir+"/", budget-1), budget)
		if state == rowNormal {
			return mutedStyle.Render(line)
		}
		return line
	}
	moved := ""
	if model.moves.Files[row.file.Path] {
		moved = " ⇄"
	}
	return indent + fileListLine(
		state, statusMark(row.file.Status), filePathBase(row.file.Path)+moved,
		statusMarkColor(row.file.Status), budget,
	)
}

func (model Model) renderDiffPane(width, height int) string {
	innerH := paneListRows(height)
	innerW := paneInnerWidth(width)
	title := model.diffPaneTitle(innerW)
	lines := model.diffPaneLines(innerW, innerH)
	return wrapPane(title, lines, width, height, model.focus == focusDiff)
}

func wrapPane(title string, lines []string, width, height int, focused bool) string {
	listRows := paneListRows(height)
	if len(lines) > listRows {
		lines = lines[:listRows]
	}
	for len(lines) < listRows {
		lines = append(lines, "")
	}
	content := titleStyle.Render(title) + "\n" + strings.Join(lines, "\n")
	style := paneStyle.Width(width).Height(height).MaxWidth(width).MaxHeight(height)
	if focused {
		style = style.BorderForeground(lipgloss.Color("62"))
	}
	return style.Render(content)
}

func paneListRows(height int) int {
	inner := height - 2
	if inner < 2 {
		inner = 2
	}
	return inner - 1
}
