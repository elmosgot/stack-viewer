package diff

import "strings"

// FormatDisplayUnified paints expanded unified display rows at full width.
func FormatDisplayUnified(
	display []DisplayRow,
	width, oldLine, newLine int,
	filePath string,
	windowStart, cursorStart, cursorEnd int,
	query string,
	currentMatch, colOffset int,
) string {
	codeW := displayCodeWidth(width, true)
	language := LanguageForPath(filePath)
	oldLine, newLine = clampStartLines(oldLine, newLine)
	var out strings.Builder
	for offset, item := range display {
		absIndex := windowStart + offset
		cursor := absIndex >= cursorStart && absIndex < cursorEnd
		current := query != "" && absIndex == currentMatch
		if item.Kind == displayKindCollapse {
			oldLine, newLine = writeCollapseRow(&out, item.HiddenCount, width, oldLine, newLine)
			continue
		}
		line, nextOld, nextNew := paintUnifiedRow(
			item, oldLine, newLine, codeW, language, cursor, query, current, colOffset,
		)
		out.WriteString(line)
		out.WriteByte('\n')
		oldLine, newLine = nextOld, nextNew
	}
	return strings.TrimRight(out.String(), "\n")
}

func paintUnifiedRow(
	item DisplayRow,
	oldLine, newLine, codeW int,
	language string,
	cursor bool,
	query string,
	current bool,
	colOffset int,
) (string, int, int) {
	nums := advanceLineNumbers(item.Row, oldLine, newLine)
	switch item.Unified {
	case UnifiedRemoved:
		mode := sideMode(item.Row.Left, KindRemoved, paintModeDeletedFile, paintModeDiff)
		line := paintUnifiedHalf(
			item.Row.Left, nums.oldNum, "−", codeW, language,
			mode, KindRemoved, cursor, query, current,
			item.Row.MovedLeft, item.Row.FuzzyLeft, "«", colOffset,
		)
		return line, nums.nextOld, nums.nextNew
	case UnifiedAdded:
		mode := sideMode(item.Row.Right, KindAdded, paintModeAddedFile, paintModeDiff)
		line := paintUnifiedHalf(
			item.Row.Right, nums.newNum, "+", codeW, language,
			mode, KindAdded, cursor, query, current,
			item.Row.MovedRight, item.Row.FuzzyRight, "»", colOffset,
		)
		return line, nums.nextOld, nums.nextNew
	case UnifiedInline:
		segs := mergeInlineSegments(item.Row.Left, item.Row.Right)
		num := nums.oldNum
		if num == "" {
			num = nums.newNum
		}
		mark := "±"
		moved := item.Row.MovedLeft || item.Row.MovedRight
		fuzzy := item.Row.FuzzyLeft || item.Row.FuzzyRight
		line := paintUnifiedHalf(
			segs, num, mark, codeW, language,
			paintModeDiff, KindRemoved, cursor, query, current,
			moved, fuzzy, "«", colOffset,
		)
		return line, nums.nextOld, nums.nextNew
	default:
		segs := item.Row.Right
		num := nums.newNum
		if !sideHasText(segs) {
			segs = item.Row.Left
			num = nums.oldNum
		}
		line := paintUnifiedHalf(
			segs, num, " ", codeW, language,
			paintModeDiff, KindUnchanged, cursor, query, current,
			false, false, "", colOffset,
		)
		return line, nums.nextOld, nums.nextNew
	}
}

func paintUnifiedHalf(
	segments []Segment,
	num, mark string,
	codeW int,
	language string,
	mode paintMode,
	changeKind SegmentKind,
	cursor bool,
	query string,
	current bool,
	moved, fuzzy bool,
	movedMark string,
	colOffset int,
) string {
	if moved {
		mark = movedMark
		if fuzzy {
			mark = "~"
		}
	}
	code := paintSide(segments, language, mode, query, current)
	return formatHalf(cursor, num, mark, code, codeW, changeKind, mode, colOffset)
}
