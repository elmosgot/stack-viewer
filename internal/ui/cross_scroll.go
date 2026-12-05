package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) scrollCross(delta int) Model {
	peer := model.crossPeer
	if peer == nil {
		return model.scrollDiff(delta)
	}
	curTotal := model.diffLineCount()
	peerTotal := len(diff.CollapseUnchanged(peer.rows))
	visible := model.diffVisibleRows()
	offset := peer.scroll - model.diffScroll
	model.diffScroll = clampScroll(model.diffScroll+delta, curTotal, visible)
	peer.scroll = clampScroll(model.diffScroll+offset, peerTotal, visible)
	model.crossPeer = peer
	return model
}

func (model Model) scrollCrossRight(delta int) Model {
	peer := model.crossPeer
	if peer == nil {
		return model
	}
	peerTotal := len(diff.CollapseUnchanged(peer.rows))
	visible := model.diffVisibleRows()
	peer.scroll = clampScroll(peer.scroll+delta, peerTotal, visible)
	model.crossPeer = peer
	return model
}

func (model Model) scrollCrossLeft(delta int) Model {
	peer := model.crossPeer
	if peer == nil {
		return model
	}
	visible := model.diffVisibleRows()
	model.diffScroll = clampScroll(model.diffScroll+delta, model.diffLineCount(), visible)
	return model
}
