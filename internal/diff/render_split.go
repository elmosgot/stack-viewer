package diff

import (
	"fmt"
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

// FormatDisplaySplit paints left and right halves from independent scroll starts.
// leftHalf is preferred left half total width (0 = equal halves).
func FormatDisplaySplit(
	display []DisplayRow,
	width, rows, leftStart, rightStart int,
	filePath string,
	status source.Status,
	cursorStart, cursorEnd int,
	query string,
	currentMatch, colOffset, leftHalf int,
) string {
	if leftStart == rightStart {
		return formatAlignedWindow(
			display, width, rows, leftStart, filePath, status,
			cursorStart, cursorEnd, query, currentMatch, colOffset, leftHalf,
		)
	}
	leftCode, rightCode := sideCodeWidths(width, leftHalf)
	language := LanguageForPath(filePath)
	oldLine, _ := StartingLineNumbers(display, leftStart)
	_, newLine := StartingLineNumbers(display, rightStart)
	oldLine, newLine = clampStartLines(oldLine, newLine)
	var out strings.Builder
	for i := 0; i < rows; i++ {
		leftIdx := leftStart + i
		rightIdx := rightStart + i
		leftCursor := leftIdx >= cursorStart && leftIdx < cursorEnd
		rightCursor := rightIdx >= cursorStart && rightIdx < cursorEnd
		left, nextOld := paintSplitHalf(
			display, leftIdx, oldLine, leftCode, language, status, leftCursor, true,
			query, currentMatch, colOffset,
		)
		right, nextNew := paintSplitHalf(
			display, rightIdx, newLine, rightCode, language, status, rightCursor, false,
			query, currentMatch, colOffset,
		)
		out.WriteString(left)
		out.WriteString(right)
		out.WriteByte('\n')
		oldLine, newLine = nextOld, nextNew
	}
	return strings.TrimRight(out.String(), "\n")
}

func formatAlignedWindow(
	display []DisplayRow,
	width, rows, start int,
	filePath string,
	status source.Status,
	cursorStart, cursorEnd int,
	query string,
	currentMatch, colOffset, leftHalf int,
) string {
	if start < 0 {
		start = 0
	}
	end := start + rows
	if start > len(display) {
		start = len(display)
	}
	if end > len(display) {
		end = len(display)
	}
	oldLine, newLine := StartingLineNumbers(display, start)
	return FormatDisplay(
		display[start:end], width, oldLine, newLine, filePath, status,
		start, cursorStart, cursorEnd, query, currentMatch, colOffset, leftHalf,)
}

func paintSplitHalf(
	display []DisplayRow,
	index, lineNum, codeW int,
	language string,
	status source.Status,
	cursor, left bool,
	query string,
	currentMatch, colOffset int,
) (string, int) {
	if index < 0 || index >= len(display) {
		return blankHalf(codeW), lineNum
	}
	item := display[index]
	if item.Kind == displayKindCollapse {
		return collapseHalf(item.HiddenCount, codeW, cursor), lineNum + item.HiddenCount
	}
	current := query != "" && index == currentMatch
	if left {
		nums := advanceLineNumbers(item.Row, lineNum, 1)
		return paintLeftHalf(
			item.Row, nums.oldNum, codeW, language, status, cursor, query, current, colOffset,
		), nums.nextOld
	}
	nums := advanceLineNumbers(item.Row, 1, lineNum)
	return paintRightHalf(
		item.Row, nums.newNum, codeW, language, status, cursor, query, current, colOffset,
	), nums.nextNew
}

func collapseHalf(hidden, codeW int, cursor bool) string {
	cursorMark := " "
	if cursor {
		cursorMark = ">"
	}
	label := fmt.Sprintf("⋯ %d unchanged", hidden)
	return cursorMark + collapseStyle.Render(padTrunc(label, 7+codeW))
}
