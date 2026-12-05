package ui

import "github.com/charmbracelet/lipgloss"

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text
	}
	if width <= 1 {
		return "…"
	}
	return lipgloss.NewStyle().MaxWidth(width-1).Render(text) + "…"
}

func paneInnerWidth(width int) int {
	inner := width - 4 // border + horizontal padding
	if inner < 8 {
		return 8
	}
	return inner
}
