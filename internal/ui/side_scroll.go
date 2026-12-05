package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) onSideScrollKey(delta int, leftOnly bool) (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	if leftOnly {
		return model.scrollLeftOnly(delta), nil
	}
	return model.scrollRightOnly(delta), nil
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
		return model.alignCrossPeer()
	}
	model.rightOffset = 0
	return model
}

func (model Model) singleColumnDiff() bool {
	if model.unified {
		return true
	}
	_, status := model.selectedFileMeta()
	return status == source.StatusAdd || status == source.StatusDelete
}
