package ui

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
	const (
		maxLeftWidth  = 30
		minRightWidth = 24
	)
	leftW = model.width / 3
	if leftW > maxLeftWidth {
		leftW = maxLeftWidth
	}
	if leftW < 1 {
		leftW = 1
	}
	rightW = model.width - leftW
	if rightW < minRightWidth {
		leftW = model.width - minRightWidth
		if leftW < 1 {
			leftW = 1
		}
		rightW = model.width - leftW
	}
	if rightW < 1 {
		rightW = 1
		leftW = model.width - 1
	}
	return leftW, rightW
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
