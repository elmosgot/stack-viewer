package ui

import (
	"os"

	osc52 "github.com/aymanbagabas/go-osc52/v2"
	tea "github.com/charmbracelet/bubbletea"
)

type copiedMsg struct {
	n int
}

func copyOSC52Cmd(text string) tea.Cmd {
	if text == "" {
		return nil
	}
	return func() tea.Msg {
		_, _ = osc52.New(text).WriteTo(os.Stdout)
		return copiedMsg{n: len([]rune(text))}
	}
}

func (model Model) copySelection() (Model, tea.Cmd) {
	text := model.selectionPlainText()
	if text == "" {
		return model, nil
	}
	return model, copyOSC52Cmd(text)
}
