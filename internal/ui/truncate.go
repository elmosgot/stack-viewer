package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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

// shortenPath collapses middle path segments to "..." so the basename stays visible.
func shortenPath(path string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(path) <= width {
		return path
	}
	parts := strings.Split(path, "/")
	if len(parts) <= 1 {
		return truncate(path, width)
	}
	base := parts[len(parts)-1]
	if lipgloss.Width(base) >= width {
		return truncate(base, width)
	}

	best := ""
	bestW := -1
	n := len(parts)
	for head := 0; head < n-1; head++ {
		for tail := 1; head+tail < n; tail++ {
			var b strings.Builder
			if head > 0 {
				b.WriteString(strings.Join(parts[:head], "/"))
				b.WriteByte('/')
			}
			b.WriteString("...")
			b.WriteByte('/')
			b.WriteString(strings.Join(parts[n-tail:], "/"))
			cand := b.String()
			w := lipgloss.Width(cand)
			if w > width || w <= bestW {
				continue
			}
			best = cand
			bestW = w
		}
	}
	if best == "" {
		return truncate(path, width)
	}
	return best
}

func paneInnerWidth(width int) int {
	inner := width - 4 // border + horizontal padding
	if inner < 8 {
		return 8
	}
	return inner
}
