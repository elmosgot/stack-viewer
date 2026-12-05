package ui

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
