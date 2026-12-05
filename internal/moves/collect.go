package moves

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

// Line is one whole-line change with its source line number.
type Line struct {
	Line int
	Text string
}

// Run is a contiguous sequence of whole-line changes on one side.
type Run struct {
	Lines []Line
}

// FileSides holds removed and added whole-line runs for one path.
type FileSides struct {
	Path    string
	Removed []Run
	Added   []Run
}

// Collect extracts whole-line removed/added runs from a file's diff rows.
func Collect(path string, rows []diff.Row) FileSides {
	sides := FileSides{Path: path}
	oldLine, newLine := 1, 1
	var remBuf, addBuf []Line
	flush := func() {
		if len(remBuf) > 0 {
			sides.Removed = append(sides.Removed, Run{Lines: remBuf})
			remBuf = nil
		}
		if len(addBuf) > 0 {
			sides.Added = append(sides.Added, Run{Lines: addBuf})
			addBuf = nil
		}
	}
	for _, row := range rows {
		nums := DiffLineNumbers(row, oldLine, newLine)
		remBuf = takeWhole(remBuf, &sides.Removed, row.Left, nums.OldLine, diff.WholeLineRemoved)
		addBuf = takeWhole(addBuf, &sides.Added, row.Right, nums.NewLine, diff.WholeLineAdded)
		oldLine, newLine = nums.NextOld, nums.NextNew
	}
	flush()
	return sides
}

func takeWhole(
	buf []Line,
	out *[]Run,
	segments []diff.Segment,
	line int,
	whole func([]diff.Segment) bool,
) []Line {
	if whole(segments) && line >= 1 {
		return append(buf, Line{Line: line, Text: joinSegs(segments)})
	}
	if len(buf) > 0 {
		*out = append(*out, Run{Lines: buf})
	}
	return nil
}

type lineNums struct {
	OldLine int
	NewLine int
	NextOld int
	NextNew int
}

// DiffLineNumbers mirrors diff row numbering for collectors outside the package.
func DiffLineNumbers(row diff.Row, oldLine, newLine int) lineNums {
	nums := lineNums{NextOld: oldLine, NextNew: newLine}
	if row.LeftLine > 0 || row.RightLine > 0 {
		if row.LeftLine > 0 {
			nums.OldLine = row.LeftLine
			nums.NextOld = row.LeftLine + 1
		}
		if row.RightLine > 0 {
			nums.NewLine = row.RightLine
			nums.NextNew = row.RightLine + 1
		}
		return nums
	}
	if sideHasText(row.Left) {
		nums.OldLine = oldLine
		nums.NextOld = oldLine + 1
	}
	if sideHasText(row.Right) {
		nums.NewLine = newLine
		nums.NextNew = newLine + 1
	}
	return nums
}

func joinSegs(segments []diff.Segment) string {
	var out strings.Builder
	for _, segment := range segments {
		out.WriteString(segment.Text)
	}
	return out.String()
}

func sideHasText(segments []diff.Segment) bool {
	for _, segment := range segments {
		if segment.Text != "" {
			return true
		}
	}
	return len(segments) > 0
}
