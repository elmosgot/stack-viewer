package ui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (model Model) filesPaneTitle(innerWidth int) string {
	order := model.fileDisplayOrder()
	counter := "0/0"
	if len(order) > 0 {
		pos := fileDisplayPos(order, model.fileIdx)
		idx := pos + 1
		if idx < 1 {
			idx = 1
		}
		if idx > len(order) {
			idx = len(order)
		}
		counter = strconv.Itoa(idx) + "/" + strconv.Itoa(len(order))
	}
	return formatDiffTitle("Files", "", counter, innerWidth)
}

func (model Model) diffPaneTitle(innerWidth int) string {
	counter := model.changeCounterText()
	if modes := model.diffModeMarker(); modes != "" {
		counter = modes + " " + counter
	}
	if model.rightOffset != 0 {
		counter = formatOffsetMarker(model.rightOffset) + " " + counter
	}
	prefix := "Diff"
	path := ""
	if peer := model.crossPeer; peer != nil {
		cur, _ := model.selectedFileMeta()
		prefix = "Diff · "
		if peer.holdLeft {
			path = cur + " » " + peer.path
		} else {
			path = peer.path + " » " + cur
		}
		return formatDiffTitle(prefix, path, counter, innerWidth)
	}
	if filePath, _ := model.selectedFileMeta(); filePath != "" {
		prefix = "Diff · "
		path = filePath
	}
	return formatDiffTitle(prefix, path, counter, innerWidth)
}

func (model Model) diffModeMarker() string {
	parts := make([]string, 0, 2)
	if label := model.viewMode.label(); label != "" {
		parts = append(parts, label)
	}
	policy := model.whitespacePolicy()
	if policy != wsTrim {
		parts = append(parts, whitespaceLabel(policy))
	}
	return strings.Join(parts, " · ")
}

func formatOffsetMarker(offset int) string {
	if offset > 0 {
		return "offset +" + strconv.Itoa(offset)
	}
	return "offset " + strconv.Itoa(offset)
}

func formatDiffTitle(prefix, path, counter string, width int) string {
	if width < 8 {
		width = 8
	}
	counterW := lipgloss.Width(counter)
	gap := 1
	leftBudget := width - counterW - gap
	if leftBudget < 4 {
		return truncate(counter, width)
	}
	pathBudget := leftBudget - lipgloss.Width(prefix)
	if pathBudget < 1 {
		pathBudget = 1
	}
	path = shortenTitlePath(path, pathBudget)
	left := prefix + path
	leftW := lipgloss.Width(left)
	spaces := width - leftW - counterW
	if spaces < 1 {
		spaces = 1
	}
	return left + strings.Repeat(" ", spaces) + counter
}

func shortenTitlePath(path string, width int) string {
	const sep = " » "
	left, right, ok := strings.Cut(path, sep)
	if !ok {
		return shortenPath(path, width)
	}
	sepW := lipgloss.Width(sep)
	if width <= sepW+2 {
		return shortenPath(path, width)
	}
	each := (width - sepW) / 2
	if each < 1 {
		each = 1
	}
	leftShort := shortenPath(left, each)
	rightBudget := width - sepW - lipgloss.Width(leftShort)
	if rightBudget < 1 {
		rightBudget = 1
	}
	return leftShort + sep + shortenPath(right, rightBudget)
}
