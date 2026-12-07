package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func dimFrame(frame string, width, height int) string {
	lines := strings.Split(frame, "\n")
	out := make([]string, 0, height)
	for i := 0; i < height; i++ {
		plain := ""
		if i < len(lines) {
			plain = ansi.Strip(lines[i])
		}
		if lipgloss.Width(plain) < width {
			plain += strings.Repeat(" ", width-lipgloss.Width(plain))
		}
		plain = truncate(plain, width)
		out = append(out, mutedStyle.Width(width).MaxWidth(width).Render(plain))
	}
	return strings.Join(out, "\n")
}

func placeOverlay(base, overlay string, width, height int) string {
	baseLines := strings.Split(base, "\n")
	for len(baseLines) < height {
		baseLines = append(baseLines, mutedStyle.Width(width).Render(strings.Repeat(" ", width)))
	}
	ovLines := strings.Split(overlay, "\n")
	ovH := len(ovLines)
	ovW := lipgloss.Width(overlay)
	startY := (height - ovH) / 2
	startX := (width - ovW) / 2
	if startY+ovH > height {
		startY = height - ovH
	}
	if startY < 0 {
		startY = 0
	}
	if startX+ovW > width {
		startX = width - ovW
	}
	if startX < 0 {
		startX = 0
	}
	for i, ol := range ovLines {
		y := startY + i
		if y >= height {
			break
		}
		baseLines[y] = spliceOverlayLine(baseLines[y], ol, startX, width)
	}
	return strings.Join(baseLines[:height], "\n")
}

func spliceOverlayLine(baseLine, overlay string, startX, totalWidth int) string {
	plain := ansi.Strip(baseLine)
	cells := []rune(plain)
	for len(cells) < totalWidth {
		cells = append(cells, ' ')
	}
	if startX > totalWidth {
		startX = totalWidth
	}
	avail := totalWidth - startX
	if avail <= 0 {
		return mutedStyle.Render(string(cells[:totalWidth]))
	}
	if lipgloss.Width(overlay) > avail {
		overlay = lipgloss.NewStyle().MaxWidth(avail).Render(overlay)
	}
	left := mutedStyle.Render(string(cells[:startX]))
	ovW := lipgloss.Width(overlay)
	end := startX + ovW
	right := ""
	if end < totalWidth {
		right = mutedStyle.Render(string(cells[end:totalWidth]))
	}
	return left + overlay + right
}
