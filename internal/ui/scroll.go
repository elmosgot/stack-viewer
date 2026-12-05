package ui

// ensureScroll keeps cursorIdx visible inside [scroll, scroll+visible).
func ensureScroll(scroll, cursorIdx, visible, total int) int {
	if visible < 1 {
		visible = 1
	}
	if total <= visible {
		return 0
	}
	if cursorIdx < scroll {
		return cursorIdx
	}
	if cursorIdx >= scroll+visible {
		return cursorIdx - visible + 1
	}
	maxScroll := total - visible
	if scroll > maxScroll {
		return maxScroll
	}
	if scroll < 0 {
		return 0
	}
	return scroll
}

// scrollToChangeBlock keeps blockStart in a comfort band (~25%–75% of the
// viewport). If already there, scroll is unchanged; otherwise the block is
// placed near the 25% line so some context remains above.
func scrollToChangeBlock(scroll, blockStart, total, visible int) int {
	if visible < 1 {
		visible = 1
	}
	if total <= visible {
		return 0
	}
	topPad := visible * 25 / 100
	bottomKeep := visible * 75 / 100
	offset := blockStart - scroll
	inView := blockStart >= scroll && blockStart < scroll+visible
	if inView && offset >= topPad && offset <= bottomKeep {
		return scroll
	}
	return clampScroll(blockStart-topPad, total, visible)
}

func windowSlice[T any](items []T, scroll, visible int) []T {
	if len(items) == 0 {
		return items
	}
	if visible < 1 {
		visible = 1
	}
	if scroll < 0 {
		scroll = 0
	}
	if scroll >= len(items) {
		scroll = len(items) - 1
	}
	end := scroll + visible
	if end > len(items) {
		end = len(items)
	}
	return items[scroll:end]
}
