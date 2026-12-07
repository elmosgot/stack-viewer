package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

const (
	wheelScrollRows   = 3
	diffLineNrHitCols = 5 // cursor + 4-wide line number on the right half
)

func (model Model) onMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	leftW, _ := model.paneWidths()

	switch msg.Action {
	case tea.MouseActionRelease:
		if model.draggingSplit {
			model.draggingSplit = false
			return model, nil
		}
		if model.draggingDiffSplit {
			model.draggingDiffSplit = false
			return model, nil
		}
		if model.draggingSourcesSplit {
			model.draggingSourcesSplit = false
			return model, nil
		}
		if model.selection.dragging {
			model.selection.dragging = false
			model.selection.active = true
			return model.copySelection()
		}
		return model, nil
	case tea.MouseActionMotion:
		if model.draggingSplit {
			return model.setLeftWidth(msg.X), nil
		}
		if model.draggingDiffSplit {
			return model.setDiffLeftHalfFromX(msg.X, msg.Ctrl), nil
		}
		if model.draggingSourcesSplit {
			return model.setSourcesHeight(msg.Y - 1), nil
		}
		if model.selection.dragging {
			hit := model.hitTest(msg.X, msg.Y)
			if hit.ok && hit.region == model.selection.region {
				model.selection.bRow = hit.row
				model.selection.bCol = hit.col
				model.selection.active = true
			}
			return model, nil
		}
		return model, nil
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			if absInt(msg.X-leftW) <= splitDragSlop {
				model.clearSelection()
				model.draggingSplit = true
				return model.setLeftWidth(msg.X), nil
			}
			if model.canDragDiffSplit() && model.inDiffLineNrHit(msg.X) {
				model.clearSelection()
				model.draggingDiffSplit = true
				return model.setDiffLeftHalfFromX(msg.X, msg.Ctrl), nil
			}
			if msg.X < leftW && absInt(msg.Y-model.sourcesFilesDividerY()) <= splitDragSlop {
				model.clearSelection()
				model.draggingSourcesSplit = true
				return model.setSourcesHeight(msg.Y - 1), nil
			}
			hit := model.hitTest(msg.X, msg.Y)
			if !hit.ok {
				model.clearSelection()
				return model, nil
			}
			model.selection = textSelection{
				active:   true,
				dragging: true,
				region:   hit.region,
				aRow:     hit.row,
				aCol:     hit.col,
				bRow:     hit.row,
				bCol:     hit.col,
			}
			return model, nil
		}
		if msg.Button != tea.MouseButtonWheelUp && msg.Button != tea.MouseButtonWheelDown {
			return model, nil
		}
		if msg.X < leftW {
			return model.onLeftWheel(msg)
		}
		delta := wheelScrollRows
		if msg.Button == tea.MouseButtonWheelUp {
			delta = -wheelScrollRows
		}
		switch {
		case msg.Alt && msg.Ctrl:
			return model.scrollLeftOnly(delta), nil
		case msg.Alt:
			return model.scrollRightOnly(delta), nil
		default:
			return model.scrollDiff(delta), nil
		}
	default:
		return model, nil
	}
}

func (model Model) onLeftWheel(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	delta := wheelScrollRows
	if msg.Button == tea.MouseButtonWheelUp {
		delta = -wheelScrollRows
	}
	sourcesH, _ := model.leftSplitHeights()
	overFiles := msg.Y >= 1+sourcesH
	switch {
	case overFiles && model.focus == focusFiles:
		return model.scrollFilesView(delta), nil
	case !overFiles && model.focus == focusSources:
		return model.scrollSourcesView(delta), nil
	default:
		return model, nil
	}
}

func (model Model) scrollSourcesView(delta int) Model {
	sourcesH, _ := model.leftSplitHeights()
	visible := paneListRows(sourcesH)
	total := len(model.sourceRows())
	model.entryScroll = clampScroll(model.entryScroll+delta, total, visible)
	return model
}

func (model Model) scrollFilesView(delta int) Model {
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	total := len(model.fileListRows())
	model.fileScroll = clampScroll(model.fileScroll+delta, total, visible)
	return model
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (model Model) canDragDiffSplit() bool {
	return !model.singleColumnDiff()
}

func (model Model) diffHalfDividerX() int {
	leftW, rightW := model.paneWidths()
	innerW := paneInnerWidth(rightW)
	leftTotal, _ := diff.SideHalfTotals(innerW, model.diffLeftHalf)
	return leftW + 2 + leftTotal
}

func (model Model) inDiffLineNrHit(x int) bool {
	start := model.diffHalfDividerX()
	return x >= start && x < start+diffLineNrHitCols
}

func (model Model) setDiffLeftHalfFromX(x int, ctrl bool) Model {
	leftW, rightW := model.paneWidths()
	innerW := paneInnerWidth(rightW)
	leftHalf := x - leftW - 2
	if ctrl && absInt(leftHalf-innerW/2) <= diffSplitSnap {
		model.diffLeftHalf = 0
		return model
	}
	model.diffLeftHalf = diff.ClampLeftHalf(innerW, leftHalf)
	return model
}
