package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

type selRegion int

const (
	selNone selRegion = iota
	selHeaderRepo
	selHeaderSource
	selSources
	selFiles
	selDiffTitle
	selDiffLeft
	selDiffRight
)

type textSelection struct {
	active   bool
	dragging bool
	region   selRegion
	aRow     int
	aCol     int
	bRow     int
	bCol     int
}

func (model *Model) clearSelection() {
	model.selection = textSelection{}
}

func (model Model) hasSelection() bool {
	return model.selection.active
}

func (sel textSelection) normalized() (row0, col0, row1, col1 int) {
	row0, col0 = sel.aRow, sel.aCol
	row1, col1 = sel.bRow, sel.bCol
	if row1 < row0 || (row1 == row0 && col1 < col0) {
		return row1, col1, row0, col0
	}
	return row0, col0, row1, col1
}

func (model Model) selectionPlainText() string {
	if !model.selection.active {
		return ""
	}
	sel := model.selection
	switch sel.region {
	case selHeaderRepo:
		return model.repo
	case selHeaderSource:
		return model.selectedSourceLabel()
	case selDiffTitle:
		path, _ := model.selectedFileMeta()
		return path
	}
	lines := model.regionPlainLines(sel.region)
	if len(lines) == 0 {
		return ""
	}
	row0, col0, row1, col1 := sel.normalized()
	if row0 < 0 {
		row0 = 0
	}
	if row1 >= len(lines) {
		row1 = len(lines) - 1
	}
	if row1 < row0 {
		return ""
	}
	var b strings.Builder
	for r := row0; r <= row1; r++ {
		line := lines[r]
		start, end := 0, cellWidth(line)
		if r == row0 {
			start = col0
		}
		if r == row1 {
			end = col1 + 1
		}
		if end < start {
			end = start
		}
		part := cellSlice(line, start, end)
		b.WriteString(part)
		if r < row1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func (model Model) regionPlainLines(region selRegion) []string {
	switch region {
	case selSources:
		return model.sourcesPlainLines()
	case selFiles:
		return model.filesPlainLines()
	case selDiffLeft, selDiffRight:
		return model.diffHalfPlainLines(region == selDiffRight)
	default:
		return nil
	}
}

func (model Model) sourcesPlainLines() []string {
	sourcesH, _ := model.leftSplitHeights()
	visible := paneListRows(sourcesH)
	innerW := paneInnerWidth(model.paneWidthsLeft())
	rows := model.sourceRows()
	window := windowSlice(rows, model.entryScroll, visible)
	out := make([]string, 0, len(window))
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
		out = append(out, ansi.Strip(sourceListLine(state, label, row.badges, innerW)))
	}
	if len(out) == 0 {
		return []string{ansi.Strip(mutedStyle.Render("(no sources)"))}
	}
	return out
}

func (model Model) filesPlainLines() []string {
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	innerW := paneInnerWidth(model.paneWidthsLeft()) - 2
	if innerW < 4 {
		innerW = 4
	}
	rows := model.fileListRows()
	window := windowSlice(rows, model.fileScroll, visible)
	out := make([]string, 0, len(window))
	for i, row := range window {
		out = append(out, ansi.Strip(model.renderFileListRow(row, model.fileScroll+i, innerW)))
	}
	if len(out) == 0 {
		return []string{ansi.Strip(mutedStyle.Render("(no changed files)"))}
	}
	return out
}

func (model Model) paneWidthsLeft() int {
	leftW, _ := model.paneWidths()
	return leftW
}

func (model Model) diffHalfPlainLines(right bool) []string {
	_, rightW := model.paneWidths()
	innerH := paneListRows(model.bodyHeight())
	innerW := paneInnerWidth(rightW)
	painted := model.diffPaneLines(innerW, innerH)
	leftTotal, rightTotal := 0, innerW
	if !model.singleColumnDiff() {
		leftTotal, rightTotal = diff.SideHalfTotals(innerW, model.diffLeftHalf)
	}
	out := make([]string, 0, len(painted))
	for _, line := range painted {
		plain := ansi.Strip(line)
		if model.singleColumnDiff() {
			out = append(out, plain)
			continue
		}
		if right {
			out = append(out, cellSlice(plain, leftTotal, leftTotal+rightTotal))
		} else {
			out = append(out, cellSlice(plain, 0, leftTotal))
		}
	}
	return out
}

func cellWidth(text string) int {
	return lipgloss.Width(text)
}

func cellSlice(text string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end <= start {
		return ""
	}
	var b strings.Builder
	col := 0
	for _, r := range text {
		w := lipgloss.Width(string(r))
		if w < 1 {
			w = 1
		}
		next := col + w
		if next > start && col < end {
			b.WriteRune(r)
		}
		col = next
		if col >= end {
			break
		}
	}
	return b.String()
}
