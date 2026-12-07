package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var selectionStyle = lipgloss.NewStyle().
	Background(lipgloss.Color("60")).
	Foreground(lipgloss.Color("230"))

func (model Model) applySelectionHighlight(frame string) string {
	spans := model.selectionSpans()
	if len(spans) == 0 {
		return frame
	}
	lines := strings.Split(frame, "\n")
	for _, span := range spans {
		if span.row < 0 || span.row >= len(lines) || span.endX <= span.startX {
			continue
		}
		lines[span.row] = highlightLineSpan(lines[span.row], span.startX, span.endX, model.width)
	}
	return strings.Join(lines, "\n")
}

func highlightLineSpan(line string, startX, endX, termWidth int) string {
	plain := ansi.Strip(line)
	for lipgloss.Width(plain) < termWidth {
		plain += " "
	}
	plain = cellSlice(plain, 0, termWidth)
	left := cellSlice(plain, 0, startX)
	mid := cellSlice(plain, startX, endX)
	right := cellSlice(plain, endX, termWidth)
	if mid == "" {
		return line
	}
	return mutedStyle.Render(left) + selectionStyle.Render(mid) + mutedStyle.Render(right)
}
