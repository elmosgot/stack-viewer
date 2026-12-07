package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (model Model) onDiff(msg diffMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.diffSeq {
		return model, nil
	}
	model.loading = false
	model.clearDiffFind()
	if msg.err != nil {
		return model.resetDiffError(msg.err.Error()), nil
	}
	model.errMsg = ""
	if msg.stub != "" {
		return model.resetDiffStub(msg.stub), nil
	}
	model.diffRows = msg.rows
	model.diffStub = ""
	model.forceOpen = false
	model.rightOffset = 0
	model.diffColOffset = 0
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

func (model Model) resetDiffError(message string) Model {
	model.errMsg = message
	model.diffRows = nil
	model.diffStub = ""
	model.diffLanding = landTop
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.pendingLand = nil
	return model
}

func (model Model) resetDiffStub(stub string) Model {
	model.diffRows = nil
	model.diffStub = stub
	model.status = "skipped: " + stub
	model.diffLanding = landTop
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.pendingLand = nil
	model.forceOpen = false
	return model
}
