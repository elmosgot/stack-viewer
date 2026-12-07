package ui

const (
	minLeftWidth   = 16
	minRightWidth  = 24
	defaultMaxLeft = 30
	leftResizeStep = 2
	splitDragSlop  = 1
)

func (model Model) bodyHeight() int {
	h := model.height - 3
	if h < 4 {
		return 4
	}
	return h
}

func (model Model) paneWidths() (leftW, rightW int) {
	if model.width < 2 {
		return 1, 1
	}
	if model.leftWidth > 0 {
		return clampPaneWidths(model.width, model.leftWidth)
	}
	return autoPaneWidths(model.width)
}

func autoPaneWidths(total int) (leftW, rightW int) {
	leftW = total / 3
	if leftW > defaultMaxLeft {
		leftW = defaultMaxLeft
	}
	if leftW < 1 {
		leftW = 1
	}
	rightW = total - leftW
	if rightW < minRightWidth {
		leftW = total - minRightWidth
		if leftW < 1 {
			leftW = 1
		}
		rightW = total - leftW
	}
	if rightW < 1 {
		rightW = 1
		leftW = total - 1
	}
	return leftW, rightW
}

func clampPaneWidths(total, leftW int) (int, int) {
	if total < 2 {
		return 1, 1
	}
	minLeft := minLeftWidth
	minRight := minRightWidth
	if total < minLeft+minRight {
		return autoPaneWidths(total)
	}
	if leftW < minLeft {
		leftW = minLeft
	}
	maxLeft := total - minRight
	if leftW > maxLeft {
		leftW = maxLeft
	}
	return leftW, total - leftW
}

func (model Model) resizeLeft(delta int) Model {
	cur, _ := model.paneWidths()
	return model.setLeftWidth(cur + delta)
}

func (model Model) setLeftWidth(width int) Model {
	leftW, _ := clampPaneWidths(model.width, width)
	model.leftWidth = leftW
	return model
}

func (model Model) leftSplitHeights() (sourcesH, filesH int) {
	bodyH := model.bodyHeight()
	sourcesH = bodyH / 2
	if sourcesH < 4 {
		sourcesH = 4
	}
	filesH = bodyH - sourcesH
	if filesH < 4 {
		filesH = 4
		sourcesH = bodyH - filesH
		if sourcesH < 3 {
			sourcesH = 3
		}
	}
	if sourcesH+filesH > bodyH {
		filesH = bodyH - sourcesH
	}
	return sourcesH, filesH
}
