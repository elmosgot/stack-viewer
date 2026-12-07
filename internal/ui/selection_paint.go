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
		if span.y < 0 || span.y >= len(lines) || span.x1 <= span.x0 {
			continue
		}
		lines[span.y] = highlightLineSpan(lines[span.y], span.x0, span.x1, model.width)
	}
	return strings.Join(lines, "\n")
}

func highlightLineSpan(line string, x0, x1, termWidth int) string {
	plain := ansi.Strip(line)
	for lipgloss.Width(plain) < termWidth {
		plain += " "
	}
	plain = cellSlice(plain, 0, termWidth)
	left := cellSlice(plain, 0, x0)
	mid := cellSlice(plain, x0, x1)
	right := cellSlice(plain, x1, termWidth)
	if mid == "" {
		return line
	}
	return mutedStyle.Render(left) + selectionStyle.Render(mid) + mutedStyle.Render(right)
}
