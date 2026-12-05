package ui

import (
	"fmt"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
)

func (model *Model) annotateMoves() {
	path, _ := model.selectedFileMeta()
	annotateRows(model.diffRows, path, model.moves)
}

func (model Model) landOnTarget(target moves.Target) Model {
	display := diff.CollapseUnchanged(model.diffRows)
	index := displayIndexForTarget(display, target)
	if index < 0 {
		model.status = "moved line not found"
		return model
	}
	model.focus = focusDiff
	model.rightOffset = 0
	model.diffScroll = scrollToChangeBlock(
		model.diffScroll, index, len(display), model.diffVisibleRows(),
	)
	if block := diff.ChangeBlockIndex(display, index); block >= 0 {
		model.changeBlockIdx = block
	}
	model.status = ""
	return model
}

func displayIndexForTarget(display []diff.DisplayRow, target moves.Target) int {
	if target.Side == moves.SideRemoved {
		return diff.DisplayIndexForOldLine(display, target.Line)
	}
	return diff.DisplayIndexForNewLine(display, target.Line)
}

func (model Model) movedTargetAtCursor() (moves.Key, moves.Target, bool) {
	path, _ := model.selectedFileMeta()
	display := diff.CollapseUnchanged(model.diffRows)
	start, end := model.movedSearchRange(display)
	for i := start; i < end; i++ {
		item := display[i]
		if item.Kind == "collapse" {
			continue
		}
		if key, target, ok := model.movedFromRow(path, item.Row); ok {
			return key, target, true
		}
	}
	return moves.Key{}, moves.Target{}, false
}

func (model Model) movedSearchRange(display []diff.DisplayRow) (start, end int) {
	if model.changeBlockIdx >= 0 {
		start, end = diff.ChangeBlockBounds(display, model.changeBlockIdx)
		if start >= 0 {
			return start, end
		}
	}
	start = model.diffScroll
	end = start + model.diffVisibleRows()
	if end > len(display) {
		end = len(display)
	}
	if start < 0 {
		start = 0
	}
	return start, end
}

func (model Model) movedFromRow(path string, row diff.Row) (moves.Key, moves.Target, bool) {
	if row.MovedLeft && row.LeftLine > 0 {
		key := moves.Key{Path: path, Side: moves.SideRemoved, Line: row.LeftLine}
		if target, ok := model.moves.Lookup(key); ok {
			return key, target, true
		}
	}
	if row.MovedRight && row.RightLine > 0 {
		key := moves.Key{Path: path, Side: moves.SideAdded, Line: row.RightLine}
		if target, ok := model.moves.Lookup(key); ok {
			return key, target, true
		}
	}
	return moves.Key{}, moves.Target{}, false
}

func (model Model) movedStatusText() string {
	key, target, ok := model.movedTargetAtCursor()
	if !ok {
		return ""
	}
	phrase := "moved to"
	if target.Fuzzy {
		phrase = "moved (edited) to"
	}
	if key.Side == moves.SideAdded {
		phrase = "moved from"
		if target.Fuzzy {
			phrase = "moved (edited) from"
		}
	}
	return fmt.Sprintf("%s %s:%d (m)", phrase, target.Path, target.Line)
}
