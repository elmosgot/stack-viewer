package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) onDiff(msg diffMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.diffSeq {
		return model, nil
	}
	model.loading = false
	model.clearDiffFind()
	if msg.err != nil {
		model.errMsg = msg.err.Error()
		model.diffRows = nil
		model.diffStub = ""
		model.diffLanding = landTop
		model.diffScroll = 0
		model.rightOffset = 0
		model.changeBlockIdx = -1
		model.pendingLand = nil
		return model, nil
	}
	model.errMsg = ""
	if msg.stub != "" {
		model.diffRows = nil
		model.diffStub = msg.stub
		model.status = "skipped: " + msg.stub
		model.diffLanding = landTop
		model.diffScroll = 0
		model.rightOffset = 0
		model.changeBlockIdx = -1
		model.pendingLand = nil
		model.forceOpen = false
		return model, nil
	}
	model.diffRows = msg.rows
	model.diffStub = ""
	model.forceOpen = false
	model.rightOffset = 0
	model.annotateMoves()
	if model.pendingRestore != nil {
		ret := *model.pendingRestore
		model.pendingRestore = nil
		model.pendingLand = nil
		model.diffLanding = landTop
		return model.applyMoveReturn(ret), nil
	}
	if model.pendingLand != nil {
		land := *model.pendingLand
		model.pendingLand = nil
		model.diffLanding = landTop
		model.status = ""
		return model.landOnTarget(land), nil
	}
	model.syncChangeBlockIdx()
	model.diffScroll = model.nextLandingScroll()
	model.diffLanding = landTop
	model.status = ""
	return model, nil
}

func firstAvailable(entries []source.Entry) int {
	for i, entry := range entries {
		if entry.Available {
			return i
		}
	}
	if len(entries) == 0 {
		return -1
	}
	return 0
}
