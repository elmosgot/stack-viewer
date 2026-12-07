package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) paintCrossWindow(width, innerH int) string {
	peer := model.crossPeer
	curDisp := model.diffDisplay()
	peerDisp := model.rowsDisplay(peer.rows)
	curPath, curStatus := model.selectedFileMeta()
	curStart, curEnd := diff.ChangeBlockBounds(curDisp, model.changeBlockIdx)
	peerStart, peerEnd := model.peerBlockBounds(peerDisp)
	match := model.currentFindRow()
	if peer.holdLeft {
		return diff.FormatDisplayCross(
			curDisp, peerDisp, width, innerH, model.diffScroll, peer.scroll,
			curPath, peer.path, curStatus, peer.status,
			curStart, curEnd, peerStart, peerEnd,
			true, model.diffFind, match, model.diffColOffset, model.diffLeftHalf,
		)
	}
	return diff.FormatDisplayCross(
		peerDisp, curDisp, width, innerH, peer.scroll, model.diffScroll,
		peer.path, curPath, peer.status, curStatus,
		peerStart, peerEnd, curStart, curEnd,
		false, model.diffFind, match, model.diffColOffset, model.diffLeftHalf,
	)
}
