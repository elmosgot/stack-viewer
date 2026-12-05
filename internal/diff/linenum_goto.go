package diff

// DisplayIndexForNewLine returns the display index showing new-side line target, or -1.
func DisplayIndexForNewLine(display []DisplayRow, target int) int {
	return displayIndexForSide(display, target, false)
}

// DisplayIndexForOldLine returns the display index showing old-side line target, or -1.
func DisplayIndexForOldLine(display []DisplayRow, target int) int {
	return displayIndexForSide(display, target, true)
}

func displayIndexForSide(display []DisplayRow, target int, old bool) int {
	if target < 1 {
		return -1
	}
	if displayHasLineStamps(display) {
		if old {
			return displayIndexForStampedOldLine(display, target)
		}
		return displayIndexForStampedNewLine(display, target)
	}
	oldLine, newLine := 1, 1
	for index, item := range display {
		if item.Kind == displayKindCollapse {
			nextOld := oldLine + item.HiddenCount
			nextNew := newLine + item.HiddenCount
			if old && target >= oldLine && target < nextOld {
				return index
			}
			if !old && target >= newLine && target < nextNew {
				return index
			}
			oldLine, newLine = nextOld, nextNew
			continue
		}
		nums := advanceLineNumbers(item.Row, oldLine, newLine)
		if old && sideHasText(item.Row.Left) && oldLine == target {
			return index
		}
		if !old && sideHasText(item.Row.Right) && newLine == target {
			return index
		}
		oldLine, newLine = nums.nextOld, nums.nextNew
	}
	return -1
}

func displayHasLineStamps(display []DisplayRow) bool {
	for _, item := range display {
		if item.Kind != displayKindCollapse && hasLineStamps(item.Row) {
			return true
		}
	}
	return false
}

func displayIndexForStampedNewLine(display []DisplayRow, target int) int {
	for index, item := range display {
		if item.Kind == displayKindCollapse {
			continue
		}
		if item.Row.RightLine == target {
			return index
		}
	}
	return -1
}

func displayIndexForStampedOldLine(display []DisplayRow, target int) int {
	for index, item := range display {
		if item.Kind == displayKindCollapse {
			continue
		}
		if item.Row.LeftLine == target {
			return index
		}
	}
	return -1
}
