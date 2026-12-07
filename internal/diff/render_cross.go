package diff

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

// FormatDisplayCross paints left and right halves from two file displays.
// Each side has its own cursor range so n/p can highlight both counterparts.
// leftHalf is preferred left half total width (0 = equal halves).
func FormatDisplayCross(
	leftDisp, rightDisp []DisplayRow,
	width, rows, leftStart, rightStart int,
	leftPath, rightPath string,
	leftStatus, rightStatus source.Status,
	leftCursorStart, leftCursorEnd int,
	rightCursorStart, rightCursorEnd int,
	queryOnLeft bool,
	query string,
	currentMatch, colOffset, leftHalf int,
) string {
	leftCode, rightCode := sideCodeWidths(width, leftHalf)
	leftLang := LanguageForPath(leftPath)
	rightLang := LanguageForPath(rightPath)
	oldLine, _ := StartingLineNumbers(leftDisp, leftStart)
	_, newLine := StartingLineNumbers(rightDisp, rightStart)
	oldLine, newLine = clampStartLines(oldLine, newLine)
	var out strings.Builder
	for i := 0; i < rows; i++ {
		leftIdx := leftStart + i
		rightIdx := rightStart + i
		leftCursor := leftIdx >= leftCursorStart && leftIdx < leftCursorEnd
		rightCursor := rightIdx >= rightCursorStart && rightIdx < rightCursorEnd
		leftQ, leftMatch := sideQuery(query, currentMatch, queryOnLeft)
		rightQ, rightMatch := sideQuery(query, currentMatch, !queryOnLeft)
		left, nextOld := paintSplitHalf(
			leftDisp, leftIdx, oldLine, leftCode, leftLang, leftStatus, leftCursor, true,
			leftQ, leftMatch, colOffset,
		)
		right, nextNew := paintSplitHalf(
			rightDisp, rightIdx, newLine, rightCode, rightLang, rightStatus, rightCursor, false,
			rightQ, rightMatch, colOffset,
		)
		out.WriteString(left)
		out.WriteString(right)
		out.WriteByte('\n')
		oldLine, newLine = nextOld, nextNew
	}
	return strings.TrimRight(out.String(), "\n")
}

func sideQuery(query string, currentMatch int, active bool) (string, int) {
	if !active {
		return "", -1
	}
	return query, currentMatch
}
