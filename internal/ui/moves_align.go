package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
)

// landSameFileMove holds the left column on the removed lines and offsets the
// right column to the added lines (same idea as Alt+scroll while left stays).
func (model Model) landSameFileMove(from moves.Key, to moves.Target) Model {
	if model.singleColumnDiff() {
		return model.landOnTarget(to)
	}
	remLine, addLine := movePairLines(from, to)
	display := diff.CollapseUnchanged(model.diffRows)
	leftIdx := diff.DisplayIndexForOldLine(display, remLine)
	rightIdx := diff.DisplayIndexForNewLine(display, addLine)
	if leftIdx < 0 || rightIdx < 0 {
		return model.landOnTarget(to)
	}
	visible := model.diffVisibleRows()
	total := len(display)
	model.focus = focusDiff
	model.diffScroll = scrollToChangeBlock(model.diffScroll, leftIdx, total, visible)
	offsetInView := leftIdx - model.diffScroll
	rightAbs := clampScroll(rightIdx-offsetInView, total, visible)
	model.rightOffset = rightAbs - model.diffScroll
	if block := diff.ChangeBlockIndex(display, leftIdx); block >= 0 {
		model.changeBlockIdx = block
	}
	model.status = ""
	return model
}

func movePairLines(from moves.Key, to moves.Target) (remLine, addLine int) {
	if from.Side == moves.SideRemoved {
		return from.Line, to.Line
	}
	return to.Line, from.Line
}
