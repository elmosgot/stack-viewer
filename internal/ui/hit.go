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
	row, startX, endX int // inclusive startX, exclusive endX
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
