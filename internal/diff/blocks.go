package diff

const (
	blockKindNone   = 0
	blockKindChange = 1
	blockKindMoved  = 2
)

// IsChangeDisplay reports whether a display row is a change (not unchanged, not collapse).
func IsChangeDisplay(item DisplayRow) bool {
	if item.Kind == displayKindCollapse {
		return false
	}
	switch item.Unified {
	case UnifiedContext:
		return false
	case UnifiedRemoved, UnifiedAdded, UnifiedInline:
		return true
	}
	return !rowIsUnchanged(item.Row)
}

func changeBlockKind(item DisplayRow) int {
	if !IsChangeDisplay(item) {
		return blockKindNone
	}
	if item.Row.MovedLeft || item.Row.MovedRight {
		return blockKindMoved
	}
	return blockKindChange
}

// ChangeBlockStarts returns indexes of the first row of each contiguous change
// block. Moved lines (MovedLeft/MovedRight) form their own blocks so n/p can
// land on moved regions inside new or deleted files.
func ChangeBlockStarts(display []DisplayRow) []int {
	starts := make([]int, 0)
	prev := blockKindNone
	for i, item := range display {
		kind := changeBlockKind(item)
		if kind == blockKindNone {
			prev = blockKindNone
			continue
		}
		if kind != prev {
			starts = append(starts, i)
		}
		prev = kind
	}
	return starts
}

// NextChangeBlock returns the start index of the next change block after from,
// or -1 if there is none.
func NextChangeBlock(display []DisplayRow, from int) int {
	starts := ChangeBlockStarts(display)
	for _, start := range starts {
		if start > from {
			return start
		}
	}
	return -1
}

// PrevChangeBlock returns the start index of the previous change block before from,
// or -1 if there is none.
func PrevChangeBlock(display []DisplayRow, from int) int {
	starts := ChangeBlockStarts(display)
	for i := len(starts) - 1; i >= 0; i-- {
		if starts[i] < from {
			return starts[i]
		}
	}
	return -1
}

// FirstChangeBlock returns the first change block start, or -1 if none.
func FirstChangeBlock(display []DisplayRow) int {
	starts := ChangeBlockStarts(display)
	if len(starts) == 0 {
		return -1
	}
	return starts[0]
}

// LastChangeBlock returns the last change block start, or -1 if none.
func LastChangeBlock(display []DisplayRow) int {
	starts := ChangeBlockStarts(display)
	if len(starts) == 0 {
		return -1
	}
	return starts[len(starts)-1]
}
