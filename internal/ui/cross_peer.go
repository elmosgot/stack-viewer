package ui

import (
	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

// crossPeer holds the counterpart file shown beside the current file.
type crossPeer struct {
	path     string
	status   source.Status
	rows     []diff.Row
	scroll   int
	holdLeft bool // current file on left; peer on right
	fromLine int
	landLine int
	landSide moves.Side
}

func (model *Model) clearCrossPeer() {
	model.crossPeer = nil
}

func annotateRows(rows []diff.Row, path string, index moves.Index) {
	oldLine, newLine := 1, 1
	for i := range rows {
		row := &rows[i]
		nums := moves.DiffLineNumbers(*row, oldLine, newLine)
		row.MovedLeft = false
		row.MovedRight = false
		row.FuzzyLeft = false
		row.FuzzyRight = false
		if nums.OldLine > 0 {
			if target, ok := index.Lookup(moves.Key{
				Path: path, Side: moves.SideRemoved, Line: nums.OldLine,
			}); ok {
				row.MovedLeft = true
				row.FuzzyLeft = target.Fuzzy
			}
		}
		if nums.NewLine > 0 {
			if target, ok := index.Lookup(moves.Key{
				Path: path, Side: moves.SideAdded, Line: nums.NewLine,
			}); ok {
				row.MovedRight = true
				row.FuzzyRight = target.Fuzzy
			}
		}
		oldLine, newLine = nums.NextOld, nums.NextNew
	}
}

func (model Model) alignCrossPeer() Model {
	peer := model.crossPeer
	if peer == nil {
		return model
	}
	curDisp := model.diffDisplay()
	peerDisp := model.rowsDisplay(peer.rows)
	visible := model.diffVisibleRows()
	curIdx := crossCurrentIndex(curDisp, peer)
	peerIdx := displayIndexForTarget(peerDisp, moves.Target{
		Path: peer.path, Side: peer.landSide, Line: peer.landLine,
	})
	if curIdx < 0 {
		curIdx = 0
	}
	if peerIdx < 0 {
		peerIdx = 0
	}
	model.diffScroll = scrollToChangeBlock(model.diffScroll, curIdx, len(curDisp), visible)
	offsetInView := curIdx - model.diffScroll
	peer.scroll = clampScroll(peerIdx-offsetInView, len(peerDisp), visible)
	model.rightOffset = 0
	model.diffColOffset = 0
	model.crossPeer = peer
	if block := diff.ChangeBlockIndex(curDisp, curIdx); block >= 0 {
		model.changeBlockIdx = block
	}
	return model
}

func crossCurrentIndex(display []diff.DisplayRow, peer *crossPeer) int {
	if peer.holdLeft {
		return diff.DisplayIndexForOldLine(display, peer.fromLine)
	}
	return diff.DisplayIndexForNewLine(display, peer.fromLine)
}
