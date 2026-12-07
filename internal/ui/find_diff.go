package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func (model Model) jumpFind(delta int) (tea.Model, tea.Cmd) {
	if model.focus != focusDiff || model.diffFind == "" || model.findActive {
		return model, nil
	}
	matches := model.findDiffMatches()
	if len(matches) == 0 {
		model.findMatchIdx = -1
		model.status = statusNoMatches
		return model, nil
	}
	idx := model.findMatchIdx + delta
	if idx < 0 {
		idx = len(matches) - 1
	}
	if idx >= len(matches) {
		idx = 0
	}
	return model.jumpToFindMatch(matches, idx), nil
}

func (model Model) findDiffMatches() []int {
	if model.diffFind == "" {
		return nil
	}
	display := model.diffDisplay()
	matches := make([]int, 0)
	for i, item := range display {
		if item.Kind == kindCollapse {
			continue
		}
		if containsFold(joinSegs(item.Row.Left), model.diffFind) ||
			containsFold(joinSegs(item.Row.Right), model.diffFind) {
			matches = append(matches, i)
		}
	}
	return matches
}

func joinSegs(segments []diff.Segment) string {
	var out strings.Builder
	for _, segment := range segments {
		out.WriteString(segment.Text)
	}
	return out.String()
}

func (model Model) syncDiffFind(fromViewport bool) Model {
	matches := model.findDiffMatches()
	if len(matches) == 0 {
		model.findMatchIdx = -1
		if model.diffFind != "" {
			model.status = statusNoMatches
		}
		return model
	}
	idx := 0
	if fromViewport {
		idx = firstMatchAtOrAfter(matches, model.diffScroll)
	} else if model.findMatchIdx >= 0 && model.findMatchIdx < len(matches) {
		idx = model.findMatchIdx
	}
	return model.jumpToFindMatch(matches, idx)
}

func (model Model) jumpToFindMatch(matches []int, idx int) Model {
	model.findMatchIdx = idx
	model.rightOffset = 0
	model.diffColOffset = 0
	displayLen := model.diffLineCount()
	model.diffScroll = scrollToChangeBlock(
		model.diffScroll, matches[idx], displayLen, model.diffVisibleRows(),
	)
	model.status = "find: " + itoa(idx+1) + "/" + itoa(len(matches))
	return model
}

func firstMatchAtOrAfter(matches []int, scroll int) int {
	for i, match := range matches {
		if match >= scroll {
			return i
		}
	}
	return 0
}

func (model *Model) clearDiffFind() {
	model.diffFind = ""
	model.findMatchIdx = -1
}

func (model Model) currentFindRow() int {
	if model.diffFind == "" || model.findMatchIdx < 0 {
		return -1
	}
	matches := model.findDiffMatches()
	if model.findMatchIdx >= len(matches) {
		return -1
	}
	return matches[model.findMatchIdx]
}

func (model Model) findStatusText() string {
	if model.diffFind == "" || model.findMatchIdx < 0 {
		return ""
	}
	total := len(model.findDiffMatches())
	if total == 0 {
		return statusNoMatches
	}
	return "find: " + itoa(model.findMatchIdx+1) + "/" + itoa(total)
}
