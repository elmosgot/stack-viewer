package diff

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const tabWidth = 4

func expandTabs(text string, col int) (string, int) {
	var out strings.Builder
	for _, runeValue := range text {
		if runeValue == '\t' {
			spaces := tabWidth - col%tabWidth
			if spaces == 0 {
				spaces = tabWidth
			}
			out.WriteString(strings.Repeat(" ", spaces))
			col += spaces
			continue
		}
		out.WriteRune(runeValue)
		col += lipgloss.Width(string(runeValue))
	}
	return out.String(), col
}
