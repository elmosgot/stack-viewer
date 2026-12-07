package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

type hitResult struct {
	ok     bool
	region selRegion
	row    int
	col    int
}

type screenSpan struct {
	y, x0, x1 int // inclusive x0, exclusive x1
}

func (model Model) hitTest(x, y int) hitResult {
	if model.width == 0 || model.height == 0 {
		return hitResult{}
	}
	if y == 0 {
		return model.hitHeader(x)
	}
	bodyH := model.bodyHeight()
	if y < 1 || y >= 1+bodyH {
		return hitResult{}
	}
	leftW, rightW := model.paneWidths()
	if x < leftW {
		return model.hitLeftColumn(x, y, leftW)
	}
	return model.hitDiffPane(x, y, leftW, rightW, bodyH)
}

func (model Model) hitHeader(x int) hitResult {
	layout := headerLayout(model.repo, model.selectedSourceLabel(), model.width)
	if layout.repoW > 0 && x >= layout.repoX && x < layout.repoX+layout.repoW {
		return hitResult{ok: true, region: selHeaderRepo, row: 0, col: x - layout.repoX}
	}
	if layout.selW > 0 && x >= layout.selX && x < layout.selX+layout.selW {
		return hitResult{ok: true, region: selHeaderSource, row: 0, col: x - layout.selX}
	}
	return hitResult{}
}

type headerSegs struct {
	repoX, repoW int
	selX, selW   int
}

func headerLayout(repo, selected string, width int) headerSegs {
	const app = "stack-viewer"
	const gap = "  "
	gapW := lipgloss.Width(gap)
	appW := lipgloss.Width(app)
	fixed := appW + gapW
	if width <= 0 {
		repoX := fixed
		if selected == "" {
			return headerSegs{repoX: repoX, repoW: lipgloss.Width(repo)}
		}
		repoW := lipgloss.Width(repo)
		return headerSegs{
			repoX: repoX, repoW: repoW,
			selX: repoX + repoW + gapW, selW: lipgloss.Width(selected),
		}
	}
	remain := width - fixed
	if remain < 4 {
		return headerSegs{}
	}
	if selected == "" {
		return headerSegs{repoX: fixed, repoW: lipgloss.Width(truncate(repo, remain))}
	}
	selBudget := remain / 2
	if selBudget < 8 {
		selBudget = 8
	}
	if selBudget > remain-4 {
		selBudget = remain - 4
	}
	if selBudget < 1 {
		selBudget = 1
	}
	sel := truncate(selected, selBudget)
	repoBudget := remain - lipgloss.Width(sel) - gapW
	if repoBudget < 4 {
		repoBudget = 4
		sel = truncate(selected, remain-repoBudget-gapW)
	}
	repoShown := truncate(repo, repoBudget)
	repoW := lipgloss.Width(repoShown)
	selW := lipgloss.Width(sel)
	return headerSegs{
		repoX: fixed, repoW: repoW,
		selX: fixed + repoW + gapW, selW: selW,
	}
}

func (model Model) hitLeftColumn(x, y, leftW int) hitResult {
	sourcesH, filesH := model.leftSplitHeights()
	divY := 1 + sourcesH
	if y < divY {
		return model.hitPaneList(x, y, 0, 1, leftW, sourcesH, selSources)
	}
	return model.hitPaneList(x, y, 0, divY, leftW, filesH, selFiles)
}

func (model Model) hitPaneList(x, y, paneX, paneY, paneW, paneH int, region selRegion) hitResult {
	innerX := paneX + 2
	innerW := paneInnerWidth(paneW)
	if region == selFiles {
		innerW -= 2
		if innerW < 4 {
			innerW = 4
		}
	}
	listY0 := paneY + 2
	listRows := paneListRows(paneH)
	if y < listY0 || y >= listY0+listRows {
		return hitResult{}
	}
	if x < innerX || x >= innerX+innerW {
		return hitResult{}
	}
	return hitResult{
		ok: true, region: region,
		row: y - listY0, col: x - innerX,
	}
}

func (model Model) hitDiffPane(x, y, leftW, rightW, bodyH int) hitResult {
	paneX, paneY := leftW, 1
	innerX := paneX + 2
	innerW := paneInnerWidth(rightW)
	titleY := paneY + 1
	if y == titleY && x >= innerX && x < innerX+innerW {
		return hitResult{ok: true, region: selDiffTitle, row: 0, col: x - innerX}
	}
	listY0 := paneY + 2
	listRows := paneListRows(bodyH)
	if y < listY0 || y >= listY0+listRows {
		return hitResult{}
	}
	if x < innerX || x >= innerX+innerW {
		return hitResult{}
	}
	col := x - innerX
	row := y - listY0
	if model.singleColumnDiff() {
		return hitResult{ok: true, region: selDiffLeft, row: row, col: col}
	}
	leftTotal, _ := diff.SideHalfTotals(innerW, model.diffLeftHalf)
	if col < leftTotal {
		return hitResult{ok: true, region: selDiffLeft, row: row, col: col}
	}
	return hitResult{ok: true, region: selDiffRight, row: row, col: col - leftTotal}
}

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
	var x0, base int
	switch sel.region {
	case selHeaderRepo:
		base = layout.repoX
		x0 = base + col0
		return []screenSpan{{y: 0, x0: x0, x1: base + col1 + 1}}
	case selHeaderSource:
		base = layout.selX
		x0 = base + col0
		return []screenSpan{{y: 0, x0: x0, x1: base + col1 + 1}}
	}
	return nil
}

func (model Model) diffTitleSelectionSpans() []screenSpan {
	leftW, rightW := model.paneWidths()
	innerX := leftW + 2
	innerW := paneInnerWidth(rightW)
	_, col0, _, col1 := model.selection.normalized()
	x0 := innerX + col0
	x1 := innerX + col1 + 1
	if x1 > innerX+innerW {
		x1 = innerX + innerW
	}
	return []screenSpan{{y: 2, x0: x0, x1: x1}}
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
		spans = append(spans, screenSpan{y: listY0 + r, x0: innerX + start, x1: innerX + end})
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
			y: listY0 + r, x0: innerX + origin + start, x1: innerX + origin + end,
		})
	}
	return spans
}
