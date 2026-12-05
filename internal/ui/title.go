package ui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (model Model) diffPaneTitle(innerWidth int) string {
	counter := model.changeCounterText()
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
	left := prefix + truncate(path, leftBudget-lipgloss.Width(prefix))
	leftW := lipgloss.Width(left)
	spaces := width - leftW - counterW
	if spaces < 1 {
		spaces = 1
	}
	return left + strings.Repeat(" ", spaces) + counter
}
