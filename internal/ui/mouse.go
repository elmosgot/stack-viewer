package ui

import tea "github.com/charmbracelet/bubbletea"

const wheelScrollRows = 3

func (model Model) onMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action != tea.MouseActionPress {
		return model, nil
	}
	if msg.Button != tea.MouseButtonWheelUp && msg.Button != tea.MouseButtonWheelDown {
		return model, nil
	}
	leftW, _ := model.paneWidths()
	if msg.X < leftW {
		return model, nil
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
}
