package ui

import "github.com/charmbracelet/lipgloss"

type rowState int

const (
	rowNormal rowState = iota
	rowSelected
	rowFocused
)

func listLine(state rowState, label string, width int) string {
	text := truncate(label, width-1)
	switch state {
	case rowFocused:
		return activeStyle.Width(width).MaxWidth(width).Render(" " + text)
	case rowSelected:
		return selectedStyle.Width(width).MaxWidth(width).Render(" " + text)
	default:
		return " " + text
	}
}

func sourceListLine(state rowState, label string, badges []badge, width int) string {
	if width < 2 {
		width = 2
	}
	// Prefer a readable #<nr> + branch prefix over status badges when the
	// column is narrow; also keeps each row to one visual line.
	minLabel := 14
	if minLabel > width-1 {
		minLabel = width - 1
	}
	badges = fitBadges(badges, width-1-minLabel)
	badgeW := badgesWidth(badges)
	labelBudget := width - 1 - badgeW
	if labelBudget < 1 {
		labelBudget = 1
	}
	text := truncate(label, labelBudget)
	pad := width - 1 - lipgloss.Width(text) - badgeW
	if pad < 0 {
		pad = 0
	}
	bg := rowBackground(state)
	prefix := " "
	body := text
	if pad > 0 {
		body += spaces(pad)
	}
	switch state {
	case rowFocused:
		return activeStyle.Render(prefix+body) + renderBadges(badges, bg)
	case rowSelected:
		return selectedStyle.Render(prefix+body) + renderBadges(badges, bg)
	default:
		return prefix + body + renderBadges(badges, bg)
	}
}

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}
