package diff

type lineNums struct {
	oldNum  string
	newNum  string
	nextOld int
	nextNew int
}

func hasLineStamps(row Row) bool {
	return row.LeftLine > 0 || row.RightLine > 0
}

func advanceLineNumbers(row Row, oldLine, newLine int) lineNums {
	if hasLineStamps(row) {
		return stampedLineNumbers(row, oldLine, newLine)
	}
	nums := lineNums{nextOld: oldLine, nextNew: newLine}
	if sideHasText(row.Left) {
		nums.oldNum = itoa(oldLine)
		nums.nextOld = oldLine + 1
	}
	if sideHasText(row.Right) {
		nums.newNum = itoa(newLine)
		nums.nextNew = newLine + 1
	}
	return nums
}

func stampedLineNumbers(row Row, oldLine, newLine int) lineNums {
	nums := lineNums{nextOld: oldLine, nextNew: newLine}
	if row.LeftLine > 0 {
		nums.oldNum = itoa(row.LeftLine)
		nums.nextOld = row.LeftLine + 1
	}
	if row.RightLine > 0 {
		nums.newNum = itoa(row.RightLine)
		nums.nextNew = row.RightLine + 1
	}
	return nums
}

// StartingLineNumbers returns the old/new counters at display[index].
func StartingLineNumbers(display []DisplayRow, index int) (oldLine, newLine int) {
	if index < 0 {
		index = 0
	}
	if oldLine, newLine, ok := stampedStart(display, index); ok {
		return oldLine, newLine
	}
	oldLine, newLine = 1, 1
	if index > len(display) {
		index = len(display)
	}
	for _, item := range display[:index] {
		if item.Kind == displayKindCollapse {
			oldLine += item.HiddenCount
			newLine += item.HiddenCount
			continue
		}
		nums := advanceLineNumbers(item.Row, oldLine, newLine)
		oldLine, newLine = nums.nextOld, nums.nextNew
	}
	return oldLine, newLine
}

func stampedStart(display []DisplayRow, index int) (oldLine, newLine int, ok bool) {
	for i := index; i < len(display); i++ {
		item := display[i]
		if item.Kind == displayKindCollapse {
			continue
		}
		if !hasLineStamps(item.Row) {
			return 0, 0, false
		}
		oldLine, newLine = 1, 1
		if item.Row.LeftLine > 0 {
			oldLine = item.Row.LeftLine
		}
		if item.Row.RightLine > 0 {
			newLine = item.Row.RightLine
		}
		return oldLine, newLine, true
	}
	return 0, 0, false
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[i:])
}
