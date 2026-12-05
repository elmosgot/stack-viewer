package ui

func (model Model) scrollCross(delta int) Model {
	peer := model.crossPeer
	if peer == nil {
		return model.scrollDiff(delta)
	}
	curTotal := model.diffLineCount()
	peerTotal := len(model.rowsDisplay(peer.rows))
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
	peerTotal := len(model.rowsDisplay(peer.rows))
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
