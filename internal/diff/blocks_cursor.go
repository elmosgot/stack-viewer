package diff

// ChangeBlockIndex returns which change block contains row, or -1.
func ChangeBlockIndex(display []DisplayRow, row int) int {
	starts := ChangeBlockStarts(display)
	for index, start := range starts {
		end := changeBlockEnd(display, start)
		if row >= start && row < end {
			return index
		}
	}
	return -1
}

// ChangeBlockBounds returns [start, end) for the change block at idx, or -1,-1.
func ChangeBlockBounds(display []DisplayRow, idx int) (start, end int) {
	starts := ChangeBlockStarts(display)
	if idx < 0 || idx >= len(starts) {
		return -1, -1
	}
	start = starts[idx]
	return start, changeBlockEnd(display, start)
}

func changeBlockEnd(display []DisplayRow, start int) int {
	if start < 0 || start >= len(display) {
		return start
	}
	kind := changeBlockKind(display[start])
	end := start
	for end < len(display) && changeBlockKind(display[end]) == kind {
		end++
	}
	return end
}
