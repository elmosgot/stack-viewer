package ui

import tea "github.com/charmbracelet/bubbletea"

const wheelScrollRows = 3

func (model Model) onMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	leftW, _ := model.paneWidths()

	switch msg.Action {
	case tea.MouseActionRelease:
		if model.draggingSplit {
			model.draggingSplit = false
			return model, nil
		}
		if model.draggingSourcesSplit {
			model.draggingSourcesSplit = false
			return model, nil
		}
		return model, nil
	case tea.MouseActionMotion:
		if model.draggingSplit {
			return model.setLeftWidth(msg.X), nil
		}
		if model.draggingSourcesSplit {
			return model.setSourcesHeight(msg.Y - 1), nil
		}
		return model, nil
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			if absInt(msg.X-leftW) <= splitDragSlop {
				model.draggingSplit = true
				return model.setLeftWidth(msg.X), nil
			}
			if msg.X < leftW && absInt(msg.Y-model.sourcesFilesDividerY()) <= splitDragSlop {
				model.draggingSourcesSplit = true
				return model.setSourcesHeight(msg.Y - 1), nil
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
