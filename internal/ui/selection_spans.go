package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) selectionSpans() []screenSpan {
	if !model.selection.active {
		return nil
	}
	sel := model.selection
	switch sel.region {
	case selHeaderRepo, selHeaderSource:
		return model.headerSelectionSpans()
	case selDiffTitle:
		return model.diffTitleSelectionSpans()
	case selSources, selFiles:
		return model.listSelectionSpans(sel.region)
	case selDiffLeft, selDiffRight:
		return model.diffSelectionSpans(sel.region)
	default:
		return nil
	}
}

func (model Model) headerSelectionSpans() []screenSpan {
	layout := headerLayout(model.repo, model.selectedSourceLabel(), model.width)
	sel := model.selection
	_, col0, _, col1 := sel.normalized()
	var startX, base int
	switch sel.region {
	case selHeaderRepo:
		base = layout.repoX
		startX = base + col0
		return []screenSpan{{row: 0, startX: startX, endX: base + col1 + 1}}
	case selHeaderSource:
		base = layout.selX
		startX = base + col0
		return []screenSpan{{row: 0, startX: startX, endX: base + col1 + 1}}
	}
	return nil
}

func (model Model) diffTitleSelectionSpans() []screenSpan {
	leftW, rightW := model.paneWidths()
	innerX := leftW + 2
	innerW := paneInnerWidth(rightW)
	_, col0, _, col1 := model.selection.normalized()
	startX := innerX + col0
	endX := innerX + col1 + 1
	if endX > innerX+innerW {
		endX = innerX + innerW
	}
	return []screenSpan{{row: 2, startX: startX, endX: endX}}
}

func (model Model) listSelectionSpans(region selRegion) []screenSpan {
	leftW, _ := model.paneWidths()
	sourcesH, _ := model.leftSplitHeights()
	paneX := 0
	paneY := 1
	innerW := paneInnerWidth(leftW)
	if region == selFiles {
		paneY = 1 + sourcesH
		innerW -= 2
		if innerW < 4 {
			innerW = 4
		}
	}
	innerX := paneX + 2
	listY0 := paneY + 2
	row0, col0, row1, col1 := model.selection.normalized()
	spans := make([]screenSpan, 0, row1-row0+1)
	for r := row0; r <= row1; r++ {
		start, end := 0, innerW
		if r == row0 {
			start = col0
		}
		if r == row1 {
			end = col1 + 1
		}
		if end > innerW {
			end = innerW
		}
		if end <= start {
			continue
		}
		spans = append(spans, screenSpan{row: listY0 + r, startX: innerX + start, endX: innerX + end})
	}
	return spans
}

func (model Model) diffSelectionSpans(region selRegion) []screenSpan {
	leftW, rightW := model.paneWidths()
	innerX := leftW + 2
	innerW := paneInnerWidth(rightW)
	listY0 := 3 // paneY 1 + border 1 + title 1
	leftTotal := innerW
	origin := 0
	if !model.singleColumnDiff() {
		var rightTotal int
		leftTotal, rightTotal = diff.SideHalfTotals(innerW, model.diffLeftHalf)
		_ = rightTotal
		if region == selDiffRight {
			origin = leftTotal
		}
	}
	halfW := leftTotal
	if region == selDiffRight && !model.singleColumnDiff() {
		_, halfW = diff.SideHalfTotals(innerW, model.diffLeftHalf)
	}
	row0, col0, row1, col1 := model.selection.normalized()
	spans := make([]screenSpan, 0, row1-row0+1)
	for r := row0; r <= row1; r++ {
		start, end := 0, halfW
		if r == row0 {
			start = col0
		}
		if r == row1 {
			end = col1 + 1
		}
		if end > halfW {
			end = halfW
		}
		if end <= start {
			continue
		}
		spans = append(spans, screenSpan{
			row: listY0 + r, startX: innerX + origin + start, endX: innerX + origin + end,
		})
	}
	return spans
}
