package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func (model Model) jumpNextBlock() (tea.Model, tea.Cmd) {
	display := model.diffDisplay()
	starts := diff.ChangeBlockStarts(display)
	files := model.filteredFiles()
	if len(starts) == 0 || model.changeBlockIdx >= len(starts)-1 {
		if model.fileIdx >= len(files)-1 {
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
		if model.fileIdx <= 0 {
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
	files := model.filteredFiles()
	if len(files) == 0 {
		model.status = "no files"
		return model, nil
	}
	next := clampIndex(model.fileIdx+delta, len(files))
	if next == model.fileIdx {
		if delta > 0 {
			model.status = "last file"
		} else {
			model.status = "first file"
		}
		return model, nil
	}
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
