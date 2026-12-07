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
		return model, nil
	case tea.MouseActionMotion:
		if model.draggingSplit {
			return model.setLeftWidth(msg.X), nil
		}
		return model, nil
	case tea.MouseActionPress:
		if msg.Button == tea.MouseButtonLeft {
			if absInt(msg.X-leftW) <= splitDragSlop {
				model.draggingSplit = true
				return model.setLeftWidth(msg.X), nil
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
	delta := 1
	if msg.Button == tea.MouseButtonWheelUp {
		delta = -1
	}
	sourcesH, _ := model.leftSplitHeights()
	overFiles := msg.Y >= 1+sourcesH
	switch {
	case overFiles && model.focus == focusFiles:
		return model.moveFile(delta)
	case !overFiles && model.focus == focusSources:
		return model.moveEntry(delta)
	default:
		return model, nil
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
