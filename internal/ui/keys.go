package ui

import tea "github.com/charmbracelet/bubbletea"

func (model Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.legendActive {
		return model.onLegendKey(msg)
	}
	if model.findActive {
		return model.onFindKey(msg)
	}
	if model.gotoActive {
		return model.onGotoKey(msg)
	}
	if model.commitPicker != nil {
		return model.onCommitPickerKey(msg)
	}
	key := msg.String()
	if key == keyEsc && model.hasSelection() {
		model.clearSelection()
		return model, nil
	}
	if key == "y" && model.hasSelection() {
		return model.copySelection()
	}
	if jump, ok := jumpFromKey(key); ok {
		return model.applyJumpKey(jump)
	}
	if next, cmd, handled := model.onNavKey(key); handled {
		return next, cmd
	}
	return model.onActionKey(key)
}

func (model Model) onLegendKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "i", keyEsc:
		return model.toggleLegend()
	case keyUp, "k":
		return model.scrollLegend(-1), nil
	case keyDown, "j":
		return model.scrollLegend(1), nil
	case "pgup":
		page := legendLayout(model.width, model.height, model.legendScroll).pageSize
		if page < 1 {
			page = 1
		}
		return model.scrollLegend(-page), nil
	case "pgdown":
		page := legendLayout(model.width, model.height, model.legendScroll).pageSize
		if page < 1 {
			page = 1
		}
		return model.scrollLegend(page), nil
	case "q", "ctrl+c":
		return model, tea.Quit
	default:
		return model, nil
	}
}

func (model Model) applyJumpKey(jump func(Model) Model) (tea.Model, tea.Cmd) {
	model = jump(model)
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	return model.loadRowEntry(rows[model.entryIdx])
}

func (model Model) onNavKey(key string) (tea.Model, tea.Cmd, bool) {
	switch key {
	case keyEsc:
		next, cmd := model.onEscKey()
		return next, cmd, true
	case "q", "ctrl+c":
		return model, tea.Quit, true
	case "tab":
		model.focus = nextFocus(model.focus)
		return model, nil, true
	case "shift+tab":
		model.focus = prevFocus(model.focus)
		return model, nil, true
	case keyUp, "k":
		next, cmd := model.move(-1)
		return next, cmd, true
	case keyDown, "j":
		next, cmd := model.move(1)
		return next, cmd, true
	case "right", "l":
		return model.onHorizNavKey(1)
	case "left", "h":
		return model.onHorizNavKey(-1)
	case "alt+up":
		next, cmd := model.onSideScrollKey(-1, false)
		return next, cmd, true
	case "alt+down":
		next, cmd := model.onSideScrollKey(1, false)
		return next, cmd, true
	case "alt+shift+up":
		next, cmd := model.onSideScrollKey(-1, true)
		return next, cmd, true
	case "alt+shift+down":
		next, cmd := model.onSideScrollKey(1, true)
		return next, cmd, true
	case "=":
		next, cmd := model.onRealignKey()
		return next, cmd, true
	case "+", "-":
		return model.onResizeKey(key)
	default:
		return model, nil, false
	}
}

func (model Model) onResizeKey(key string) (tea.Model, tea.Cmd, bool) {
	if model.focus != focusSources && model.focus != focusFiles {
		return model, nil, true
	}
	delta := leftResizeStep
	if key == "-" {
		delta = -leftResizeStep
	}
	return model.resizeLeft(delta), nil, true
}
