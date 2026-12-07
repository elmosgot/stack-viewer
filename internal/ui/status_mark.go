package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func statusMark(status source.Status) string {
	switch status {
	case source.StatusAdd:
		return "A"
	case source.StatusUntracked:
		return "?"
	case source.StatusDelete:
		return "D"
	case source.StatusConflict:
		return "U"
	default:
		return "M"
	}
}

func statusMarkColor(status source.Status) lipgloss.Color {
	switch status {
	case source.StatusAdd, source.StatusUntracked:
		return badgeGreen
	case source.StatusDelete:
		return badgeRed
	case source.StatusConflict:
		return badgeOrange
	default:
		return badgeYellow
	}
}
