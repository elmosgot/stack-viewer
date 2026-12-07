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

// fileListLine paints the status letter with its own color, then the path,
// so row selection does not wipe A/M/D coloring.
func fileListLine(state rowState, statusMark, name string, statusColor lipgloss.Color, width int) string {
	if width < 2 {
		width = 2
	}
	bg := rowBackground(state)
	prefix := styleBadge(" ", badgeMuted, bg)
	mark := styleBadge(statusMark, statusColor, bg)
	gap := styleBadge("  ", badgeMuted, bg)
	nameBudget := width - 1 - lipgloss.Width(statusMark) - 2
	if nameBudget < 1 {
		nameBudget = 1
	}
	text := truncate(name, nameBudget)
	pad := width - 1 - lipgloss.Width(statusMark) - 2 - lipgloss.Width(text)
	if pad < 0 {
		pad = 0
	}
	body := text
	if pad > 0 {
		body += spaces(pad)
	}
	switch state {
	case rowFocused:
		return prefix + mark + gap + activeStyle.Render(body)
	case rowSelected:
		return prefix + mark + gap + selectedStyle.Render(body)
	default:
		return prefix + mark + gap + body
	}
}

func sourceListLine(state rowState, label string, badges []badge, width int) string {
	if width < 2 {
		width = 2
	}
	// Prefer a readable #<nr> + branch prefix over status badges when the
	// column is narrow; also keeps each row to one visual line.
	// No fixed gutter: indent-0 section headers align with the pane title.
	minLabel := 14
	if minLabel > width {
		minLabel = width
	}
	badges = fitBadges(badges, width-minLabel)
	badgeW := badgesWidth(badges)
	labelBudget := width - badgeW
	if labelBudget < 1 {
		labelBudget = 1
	}
	text := truncate(label, labelBudget)
	pad := width - lipgloss.Width(text) - badgeW
	if pad < 0 {
		pad = 0
	}
	bg := rowBackground(state)
	body := text
	if pad > 0 {
		body += spaces(pad)
	}
	switch state {
	case rowFocused:
		return activeStyle.Render(body) + renderBadges(badges, bg)
	case rowSelected:
		return selectedStyle.Render(body) + renderBadges(badges, bg)
	default:
		return body + renderBadges(badges, bg)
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
