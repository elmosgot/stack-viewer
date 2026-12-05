package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (model Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.findActive {
		return model.onFindKey(msg)
	}
	if model.gotoActive {
		return model.onGotoKey(msg)
	}
	key := msg.String()
	if group, ok := groupFromKey(key); ok {
		return model.setGroup(group)
	}
	switch key {
	case "esc":
		return model.onEscKey()
	case "q", "ctrl+c":
		return model, tea.Quit
	case "tab":
		model.focus = nextFocus(model.focus)
		return model, nil
	case "up", "k":
		return model.move(-1)
	case "down", "j":
		return model.move(1)
	case "alt+up":
		return model.onSideScrollKey(-1, false)
	case "alt+down":
		return model.onSideScrollKey(1, false)
	case "alt+shift+up":
		return model.onSideScrollKey(-1, true)
	case "alt+shift+down":
		return model.onSideScrollKey(1, true)
	case "=":
		return model.onRealignKey()
	case "n":
		return model.jumpNextBlock()
	case "p":
		return model.jumpPrevBlock()
	case ">":
		return model.jumpFind(1)
	case "<":
		return model.jumpFind(-1)
	case "]":
		return model.jumpFile(1)
	case "[":
		return model.jumpFile(-1)
	case "f":
		return model.openFind()
	case "g":
		return model.openGoto()
	case "m":
		return model.jumpMoved()
	case "o":
		return model.onForceOpenKey()
	case "r":
		model.loading = true
		return model, loadEntriesCmd(model.repo)
	}
	return model, nil
}

func (model Model) onForceOpenKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff || model.diffStub == "" {
		return model, nil
	}
	model.loading = true
	return model.loadSelectedDiffForced(true)
}

func nextFocus(focus focusPane) focusPane {
	switch focus {
	case focusSources:
		return focusFiles
	case focusFiles:
		return focusDiff
	default:
		return focusSources
	}
}
