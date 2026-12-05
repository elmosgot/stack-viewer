package ui

import tea "github.com/charmbracelet/bubbletea"

func keyMsg(key string) tea.KeyMsg {
	switch key {
	case "alt+up":
		return tea.KeyMsg{Type: tea.KeyUp, Alt: true}
	case "alt+down":
		return tea.KeyMsg{Type: tea.KeyDown, Alt: true}
	case "alt+shift+up":
		return tea.KeyMsg{Type: tea.KeyShiftUp, Alt: true}
	case "alt+shift+down":
		return tea.KeyMsg{Type: tea.KeyShiftDown, Alt: true}
	case "=":
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("=")}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
}

func wheelMsg(x int, ctrl, alt, up bool) tea.MouseMsg {
	button := tea.MouseButtonWheelDown
	if up {
		button = tea.MouseButtonWheelUp
	}
	return tea.MouseMsg{
		X: x, Action: tea.MouseActionPress, Button: button, Ctrl: ctrl, Alt: alt,
	}
}
