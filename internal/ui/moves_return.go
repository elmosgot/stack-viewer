package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

// moveReturn bookmarks the file diff view so Esc can restore it after m.
type moveReturn struct {
	path           string
	fileIdx        int
	diffScroll     int
	rightOffset    int
	changeBlockIdx int
}

func (model *Model) pushMoveReturn() {
	path, _ := model.selectedFileMeta()
	model.moveStack = append(model.moveStack, moveReturn{
		path: path, fileIdx: model.fileIdx,
		diffScroll: model.diffScroll, rightOffset: model.rightOffset,
		changeBlockIdx: model.changeBlockIdx,
	})
}

func (model *Model) clearMoveStack() {
	model.moveStack = nil
	model.pendingRestore = nil
	model.clearCrossPeer()
}

func (model Model) popMoveReturn() (tea.Model, tea.Cmd) {
	if len(model.moveStack) == 0 {
		return model, nil
	}
	top := model.moveStack[len(model.moveStack)-1]
	model.moveStack = model.moveStack[:len(model.moveStack)-1]
	model.clearCrossPeer()
	path, _ := model.selectedFileMeta()
	if top.path == path && model.fileIdx == top.fileIdx {
		return model.applyMoveReturn(top), nil
	}
	idx := indexOfFile(model.files, source.FileInfo{Path: top.path})
	if idx < 0 {
		model.status = "return file not in list"
		return model, nil
	}
	model.fileIdx = idx
	model.fileFilter = ""
	rest := top
	model.pendingRestore = &rest
	model.pendingLand = nil
	model.focus = focusDiff
	model.syncAllScroll()
	return model.loadSelectedDiff()
}

func (model Model) applyMoveReturn(ret moveReturn) Model {
	total := model.diffLineCount()
	visible := model.diffVisibleRows()
	model.focus = focusDiff
	model.diffScroll = clampScroll(ret.diffScroll, total, visible)
	rightAbs := clampScroll(model.diffScroll+ret.rightOffset, total, visible)
	model.rightOffset = rightAbs - model.diffScroll
	model.changeBlockIdx = ret.changeBlockIdx
	model.status = ""
	return model
}

func (model Model) onEscKey() (tea.Model, tea.Cmd) {
	if model.legendActive {
		return model.toggleLegend()
	}
	if len(model.moveStack) == 0 {
		return model, nil
	}
	return model.popMoveReturn()
}

func (model Model) jumpMoved() (tea.Model, tea.Cmd) {
	from, target, ok := model.movedTargetAtCursor()
	if !ok {
		model.status = "no moved code here"
		return model, nil
	}
	model.pushMoveReturn()
	path, _ := model.selectedFileMeta()
	if target.Path == path {
		model.clearCrossPeer()
		return model.landSameFileMove(from, target), nil
	}
	return model.beginCrossPeer(from, target)
}
