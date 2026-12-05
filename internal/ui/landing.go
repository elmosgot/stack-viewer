package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) nextLandingScroll() int {
	display := diff.CollapseUnchanged(model.diffRows)
	target := -1
	switch model.diffLanding {
	case landLastBlock:
		target = diff.LastChangeBlock(display)
	default:
		target = diff.FirstChangeBlock(display)
	}
	if target < 0 {
		return 0
	}
	return scrollToChangeBlock(
		model.diffScroll, target, len(display), model.diffVisibleRows(),
	)
}

func (model *Model) syncChangeBlockIdx() {
	display := diff.CollapseUnchanged(model.diffRows)
	starts := diff.ChangeBlockStarts(display)
	if len(starts) == 0 {
		model.changeBlockIdx = -1
		return
	}
	switch model.diffLanding {
	case landLastBlock:
		model.changeBlockIdx = len(starts) - 1
	default:
		model.changeBlockIdx = 0
	}
}

func (model *Model) clampChangeBlockIdx() {
	display := diff.CollapseUnchanged(model.diffRows)
	starts := diff.ChangeBlockStarts(display)
	if len(starts) == 0 {
		model.changeBlockIdx = -1
		return
	}
	if model.changeBlockIdx < 0 {
		model.changeBlockIdx = 0
		return
	}
	if model.changeBlockIdx >= len(starts) {
		model.changeBlockIdx = len(starts) - 1
	}
}

func (model Model) changeCounterText() string {
	display := diff.CollapseUnchanged(model.diffRows)
	total := len(diff.ChangeBlockStarts(display))
	if total == 0 || model.changeBlockIdx < 0 {
		return "changes: 0/0"
	}
	return "changes: " + itoa(model.changeBlockIdx+1) + "/" + itoa(total)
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
