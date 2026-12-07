package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func statusMark(status source.Status) string {
	switch status {
	case source.StatusAdd:
		return "A"
	case source.StatusDelete:
		return "D"
	default:
		return "M"
	}
}

func statusMarkColor(status source.Status) lipgloss.Color {
	switch status {
	case source.StatusAdd:
		return badgeGreen
	case source.StatusDelete:
		return badgeRed
	default:
		return badgeYellow
	}
}
