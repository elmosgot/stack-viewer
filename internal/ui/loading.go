package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const loadingTickEvery = 400 * time.Millisecond

type loadingTickMsg struct{}

func loadingTickCmd() tea.Cmd {
	return tea.Tick(loadingTickEvery, func(time.Time) tea.Msg {
		return loadingTickMsg{}
	})
}

func (model Model) loadingLabel() string {
	dots := model.loadingFrame % 4
	return "Loading" + "..."[:dots]
}
