package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
)

func (model Model) peerBlockBounds(peerDisp []diff.DisplayRow) (start, end int) {
	peer := model.crossPeer
	if peer == nil {
		return -1, -1
	}
	curDisp := diff.CollapseUnchanged(model.diffRows)
	curStart, curEnd := diff.ChangeBlockBounds(curDisp, model.changeBlockIdx)
	if curStart < 0 {
		return -1, -1
	}
	path, _ := model.selectedFileMeta()
	minIdx, maxIdx := -1, -1
	for i := curStart; i < curEnd && i < len(curDisp); i++ {
		item := curDisp[i]
		if item.Kind == "collapse" {
			continue
		}
		for _, target := range model.peerTargetsFromRow(path, item.Row, peer.path) {
			idx := displayIndexForTarget(peerDisp, target)
			if idx < 0 {
				continue
			}
			if minIdx < 0 || idx < minIdx {
				minIdx = idx
			}
			if idx > maxIdx {
				maxIdx = idx
			}
		}
	}
	if minIdx < 0 {
		return -1, -1
	}
	return minIdx, maxIdx + 1
}

func (model Model) peerTargetsFromRow(
	path string, row diff.Row, peerPath string,
) []moves.Target {
	out := make([]moves.Target, 0, 2)
	if row.MovedLeft && row.LeftLine > 0 {
		if target, ok := model.moves.Lookup(moves.Key{
			Path: path, Side: moves.SideRemoved, Line: row.LeftLine,
		}); ok && target.Path == peerPath {
			out = append(out, target)
		}
	}
	if row.MovedRight && row.RightLine > 0 {
		if target, ok := model.moves.Lookup(moves.Key{
			Path: path, Side: moves.SideAdded, Line: row.RightLine,
		}); ok && target.Path == peerPath {
			out = append(out, target)
		}
	}
	return out
}

func (model Model) alignPeerToBlock() Model {
	peer := model.crossPeer
	if peer == nil {
		return model
	}
	curDisp := diff.CollapseUnchanged(model.diffRows)
	peerDisp := diff.CollapseUnchanged(peer.rows)
	curStart, _ := diff.ChangeBlockBounds(curDisp, model.changeBlockIdx)
	peerStart, _ := model.peerBlockBounds(peerDisp)
	if curStart < 0 || peerStart < 0 {
		return model
	}
	visible := model.diffVisibleRows()
	offsetInView := curStart - model.diffScroll
	peer.scroll = clampScroll(peerStart-offsetInView, len(peerDisp), visible)
	model.crossPeer = peer
	return model
}
