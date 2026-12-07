package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func (model Model) jumpNextBlock() (tea.Model, tea.Cmd) {
	display := model.diffDisplay()
	starts := diff.ChangeBlockStarts(display)
	if len(starts) == 0 || model.changeBlockIdx >= len(starts)-1 {
		order := model.fileDisplayOrder()
		pos := fileDisplayPos(order, model.fileIdx)
		if pos < 0 || pos >= len(order)-1 {
			model.status = "no next change block"
			return model, nil
		}
		model.diffLanding = landFirstBlock
		return model.selectFile(1)
	}
	model.changeBlockIdx++
	model.focus = focusDiff
	model.rightOffset = 0
	model.diffColOffset = 0
	model.diffScroll = scrollToChangeBlock(
		model.diffScroll, starts[model.changeBlockIdx], len(display), model.diffVisibleRows(),
	)
	model = model.alignPeerToBlock()
	model.status = ""
	return model, nil
}

func (model Model) jumpPrevBlock() (tea.Model, tea.Cmd) {
	display := model.diffDisplay()
	starts := diff.ChangeBlockStarts(display)
	if len(starts) == 0 || model.changeBlockIdx <= 0 {
		order := model.fileDisplayOrder()
		pos := fileDisplayPos(order, model.fileIdx)
		if pos <= 0 {
			model.status = "no previous change block"
			return model, nil
		}
		model.diffLanding = landLastBlock
		return model.selectFile(-1)
	}
	model.changeBlockIdx--
	model.focus = focusDiff
	model.rightOffset = 0
	model.diffColOffset = 0
	model.diffScroll = scrollToChangeBlock(
		model.diffScroll, starts[model.changeBlockIdx], len(display), model.diffVisibleRows(),
	)
	model = model.alignPeerToBlock()
	model.status = ""
	return model, nil
}

func (model Model) jumpFile(delta int) (tea.Model, tea.Cmd) {
	model.diffLanding = landTop
	return model.selectFile(delta)
}

func (model Model) selectFile(delta int) (tea.Model, tea.Cmd) {
	order := model.fileDisplayOrder()
	if len(order) == 0 {
		model.status = "no files"
		return model, nil
	}
	pos := fileDisplayPos(order, model.fileIdx)
	if pos < 0 {
		pos = 0
	}
	nextPos := clampIndex(pos+delta, len(order))
	if nextPos == pos {
		if delta > 0 {
			model.status = "last file"
		} else {
			model.status = "first file"
		}
		return model, nil
	}
	next := order[nextPos]
	model.fileIdx = next
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.focus = focusDiff
	model.revealAndFocusFile(next)
	model.syncFileScroll()
	model.loading = true
	model.status = ""
	return model.loadSelectedDiff()
}
