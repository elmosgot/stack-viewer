package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

const horizScrollStep = 4

func (model Model) onSideScrollKey(delta int, leftOnly bool) (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	if leftOnly {
		return model.scrollLeftOnly(delta), nil
	}
	return model.scrollRightOnly(delta), nil
}

func (model Model) onColScrollKey(dir int) (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	next := model.diffColOffset + dir*horizScrollStep
	if next < 0 {
		next = 0
	}
	maxOff := model.maxDiffColOffset()
	if next > maxOff {
		next = maxOff
	}
	model.diffColOffset = next
	return model, nil
}

func (model Model) maxDiffColOffset() int {
	_, rightW := model.paneWidths()
	innerW := paneInnerWidth(rightW)
	display := model.diffDisplay()
	if model.crossPeer != nil {
		peer := model.rowsDisplay(model.crossPeer.rows)
		leftCode, rightCode := diff.SideCodeWidths(innerW, model.diffLeftHalf)
		codeW := leftCode
		if rightCode < codeW {
			codeW = rightCode
		}
		leftMax := diff.MaxCodeColOffset(display, codeW)
		rightMax := diff.MaxCodeColOffset(peer, codeW)
		if rightMax > leftMax {
			return rightMax
		}
		return leftMax
	}
	_, status := model.selectedFileMeta()
	single := model.singleColumnView() || source.IsNewFile(status) || status == source.StatusDelete
	if single {
		return diff.MaxCodeColOffset(display, diff.DisplayCodeWidth(innerW, true))
	}
	leftCode, rightCode := diff.SideCodeWidths(innerW, model.diffLeftHalf)
	codeW := leftCode
	if rightCode < codeW {
		codeW = rightCode
	}
	return diff.MaxCodeColOffset(display, codeW)
}

func (model Model) onRealignKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	return model.realignSides(), nil
}

func (model Model) scrollDiff(delta int) Model {
	if model.crossPeer != nil {
		return model.scrollCross(delta)
	}
	total := model.diffLineCount()
	visible := model.diffVisibleRows()
	model.diffScroll = clampScroll(model.diffScroll+delta, total, visible)
	rightAbs := clampScroll(model.diffScroll+model.rightOffset, total, visible)
	model.rightOffset = rightAbs - model.diffScroll
	return model
}

func (model Model) scrollRightOnly(delta int) Model {
	if model.crossPeer != nil {
		return model.scrollCrossRight(delta)
	}
	if model.singleColumnDiff() {
		return model
	}
	total := model.diffLineCount()
	visible := model.diffVisibleRows()
	leftAbs := clampScroll(model.diffScroll, total, visible)
	rightAbs := clampScroll(model.diffScroll+model.rightOffset+delta, total, visible)
	model.diffScroll = leftAbs
	model.rightOffset = rightAbs - leftAbs
	return model
}

func (model Model) scrollLeftOnly(delta int) Model {
	if model.crossPeer != nil {
		return model.scrollCrossLeft(delta)
	}
	if model.singleColumnDiff() {
		return model
	}
	total := model.diffLineCount()
	visible := model.diffVisibleRows()
	rightAbs := clampScroll(model.diffScroll+model.rightOffset, total, visible)
	leftAbs := clampScroll(model.diffScroll+delta, total, visible)
	model.diffScroll = leftAbs
	model.rightOffset = rightAbs - leftAbs
	return model
}

func (model Model) realignSides() Model {
	if model.crossPeer != nil {
		model = model.alignCrossPeer()
		model.diffLeftHalf = 0
		return model
	}
	model.rightOffset = 0
	model.diffColOffset = 0
	model.diffLeftHalf = 0
	return model
}

func (model Model) singleColumnDiff() bool {
	if model.singleColumnView() {
		return true
	}
	_, status := model.selectedFileMeta()
	return source.IsNewFile(status) || status == source.StatusDelete
}
