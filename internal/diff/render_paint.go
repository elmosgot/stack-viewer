package diff

import "github.com/elmosgot/stack-viewer/internal/source"

func paintDisplayRow(
	row Row,
	oldLine, newLine, codeW int,
	language string,
	status source.Status,
	cursor bool,
	query string,
	current bool,
	colOffset int,
) (string, int, int) {
	nums := advanceLineNumbers(row, oldLine, newLine)
	switch status {
	case source.StatusAdd, source.StatusUntracked:
		line := paintRightHalf(row, nums.newNum, codeW, language, status, cursor, query, current, colOffset)
		return line, nums.nextOld, nums.nextNew
	case source.StatusDelete:
		line := paintLeftHalf(row, nums.oldNum, codeW, language, status, cursor, query, current, colOffset)
		return line, nums.nextOld, nums.nextNew
	}
	line := paintLeftHalf(row, nums.oldNum, codeW, language, status, cursor, query, current, colOffset) +
		paintRightHalf(row, nums.newNum, codeW, language, status, cursor, query, current, colOffset)
	return line, nums.nextOld, nums.nextNew
}

func paintLeftHalf(
	row Row,
	oldNum string,
	codeW int,
	language string,
	status source.Status,
	cursor bool,
	query string,
	current bool,
	colOffset int,
) string {
	leftMode, _ := paintModesForStatus(status)
	leftMode = sideMode(row.Left, KindRemoved, paintModeDeletedFile, leftMode)
	left := paintSide(row.Left, language, leftMode, query, current)
	lg := gutterMark(row.Left, KindRemoved, "−")
	if row.MovedLeft {
		lg = "«"
		if row.FuzzyLeft {
			lg = "~"
		}
	}
	return formatHalf(cursor, oldNum, lg, left, codeW, KindRemoved, leftMode, colOffset)
}

func paintRightHalf(
	row Row,
	newNum string,
	codeW int,
	language string,
	status source.Status,
	cursor bool,
	query string,
	current bool,
	colOffset int,
) string {
	_, rightMode := paintModesForStatus(status)
	rightMode = sideMode(row.Right, KindAdded, paintModeAddedFile, rightMode)
	right := paintSide(row.Right, language, rightMode, query, current)
	rg := gutterMark(row.Right, KindAdded, "+")
	if row.MovedRight {
		rg = "»"
		if row.FuzzyRight {
			rg = "~"
		}
	}
	return formatHalf(cursor, newNum, rg, right, codeW, KindAdded, rightMode, colOffset)
}

func formatHalf(
	cursor bool,
	num, mark, code string,
	codeW int,
	changeKind SegmentKind,
	mode paintMode,
	colOffset int,
) string {
	cursorMark := " "
	if cursor {
		cursorMark = ">"
	}
	numPart := lineNumStyleForMode(mode).Render(padLeft(num, 4))
	gutter := styleGutter(mark, changeKind)
	return cursorMark + numPart + gutter + padTrunc(sliceANSI(code, colOffset, codeW), codeW)
}

func blankHalf(codeW int) string {
	return formatHalf(false, "", " ", "", codeW, KindUnchanged, paintModeDiff, 0)
}
