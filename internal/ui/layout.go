package ui

const (
	minLeftWidth     = 16
	minRightWidth    = 24
	defaultMaxLeft   = 30
	leftResizeStep   = 2
	splitDragSlop    = 1
	minSourcesHeight = 4
	minFilesHeight   = 4
	diffSplitSnap    = 3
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
	if model.sourcesHeight > 0 {
		return clampLeftSplitHeights(bodyH, model.sourcesHeight)
	}
	return autoLeftSplitHeights(bodyH)
}

func autoLeftSplitHeights(bodyH int) (sourcesH, filesH int) {
	sourcesH = bodyH / 2
	if sourcesH < minSourcesHeight {
		sourcesH = minSourcesHeight
	}
	filesH = bodyH - sourcesH
	if filesH < minFilesHeight {
		filesH = minFilesHeight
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

func clampLeftSplitHeights(bodyH, sourcesH int) (int, int) {
	if bodyH < minSourcesHeight+minFilesHeight {
		return autoLeftSplitHeights(bodyH)
	}
	if sourcesH < minSourcesHeight {
		sourcesH = minSourcesHeight
	}
	maxSources := bodyH - minFilesHeight
	if sourcesH > maxSources {
		sourcesH = maxSources
	}
	return sourcesH, bodyH - sourcesH
}

func (model Model) setSourcesHeight(height int) Model {
	sourcesH, _ := clampLeftSplitHeights(model.bodyHeight(), height)
	model.sourcesHeight = sourcesH
	return model
}

// sourcesFilesDividerY is the screen row where the Files pane starts (app header at 0).
func (model Model) sourcesFilesDividerY() int {
	sourcesH, _ := model.leftSplitHeights()
	return 1 + sourcesH
}
