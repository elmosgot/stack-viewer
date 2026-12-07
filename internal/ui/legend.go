package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const legendKeyWidth = 14

func (model Model) toggleLegend() (tea.Model, tea.Cmd) {
	model.legendActive = !model.legendActive
	return model, nil
}

func (model Model) renderLegendOverlay(base string) string {
	dimmed := dimFrame(base, model.width, model.height)
	return placeOverlay(dimmed, legendBox(model.height), model.width, model.height)
}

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
	if startY < 0 {
		startY = 0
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
	left := mutedStyle.Render(string(cells[:startX]))
	ovW := lipgloss.Width(overlay)
	end := startX + ovW
	if end > totalWidth {
		end = totalWidth
	}
	right := ""
	if end < totalWidth {
		right = mutedStyle.Render(string(cells[end:totalWidth]))
	}
	return left + overlay + right
}

func legendBox(termHeight int) string {
	cols := lipgloss.JoinHorizontal(
		lipgloss.Top,
		legendSourcesColumn(),
		strings.Repeat(" ", 3),
		legendDiffColumn(),
		strings.Repeat(" ", 3),
		legendHotkeysColumn(),
	)
	body := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Legend"),
		"",
		cols,
		"",
		mutedStyle.Render("i or esc to close"),
	)
	maxH := termHeight - 2
	if maxH < 8 {
		maxH = 8
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 2).
		MaxHeight(maxH).
		Render(body)
}

func legendSourcesColumn() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Sources"),
		legendLine("*", badgeWhite, "current branch"),
		legendLine("wt", badgeMuted, "linked worktree"),
		legendLine("#N", badgeWhite, "pull request number"),
		legendLine("M", badgeGreen, "merged into default"),
		legendLine("G", badgeOrange, "upstream gone"),
		legendLine("L", badgeMuted, "local only"),
		legendLine("↑n", badgeYellow, "ahead of upstream"),
		legendLine("↓n", badgeCyan, "behind upstream"),
		legendLine("S", badgeMuted, "stale (>30 days)"),
		legendLine("W", badgeYellow, "dirty worktree"),
		"",
		titleStyle.Render("Pull requests"),
		legendLine("R", badgeGreen, "ready for review"),
		legendLine("D", badgeBlue, "draft"),
		legendLine("A", badgeGreen, "approved"),
		legendLine("C", badgeRed, "changes requested"),
		legendLine("✓", badgeGreen, "CI pass"),
		legendLine("✗", badgeRed, "CI fail"),
		legendLine("…", badgeYellow, "CI pending"),
		legendLine("X", badgeRed, "merge conflicts"),
	)
}

func legendDiffColumn() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Files"),
		legendLine("A", badgeGreen, "added"),
		legendLine("?", badgeGreen, "untracked"),
		legendLine("M", badgeYellow, "modified"),
		legendLine("D", badgeRed, "deleted"),
		legendLine("U", badgeOrange, "unmerged conflict"),
		legendLine("⇄", badgeCyan, "move in this file"),
		"",
		titleStyle.Render("Diff"),
		legendLine(">", badgeWhite, "current change block"),
		legendLine("−", badgeRed, "removed"),
		legendLine("+", badgeGreen, "added"),
		legendLine("« »", badgeCyan, "moved code"),
		legendLine("~", badgeOrange, "fuzzy move"),
	)
}

func legendHotkeysColumn() string {
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Hotkeys"),
		"",
		titleStyle.Render("Navigate"),
		legendKeyLine("↑↓ / jk", "move / scroll"),
		legendKeyLine("tab", "cycle focus"),
		legendKeyLine("→ / l", "expand / scroll diff right"),
		legendKeyLine("← / h", "collapse / scroll diff left"),
		legendKeyLine("+ / -", "resize left pane"),
		legendKeyLine("=", "realign diff sides"),
		legendKeyLine("Alt+↑↓", "scroll right only"),
		legendKeyLine("Alt+Shift+↑↓", "scroll left only"),
		legendKeyLine("wheel", "scroll under pointer"),
		"",
		titleStyle.Render("Actions"),
		legendKeyLine("n / p", "next / prev change"),
		legendKeyLine("] / [", "next / prev file"),
		legendKeyLine("f", "filter / find"),
		legendKeyLine("< / >", "prev / next find"),
		legendKeyLine("g", "goto line / PR"),
		legendKeyLine("b", "linked PR / branch"),
		legendKeyLine("c", "commit picker"),
		legendKeyLine("m", "jump moved code"),
		legendKeyLine("o", "open large stub"),
		legendKeyLine("e", "expand unchanged"),
		legendKeyLine("u", "unified / side-by-side"),
		legendKeyLine("w", "whitespace mode"),
		legendKeyLine("1 / 2 / 3", "conflict ours / theirs / both"),
		legendKeyLine("F1", "jump to local"),
		legendKeyLine("F2", "jump to current"),
		legendKeyLine("r", "refresh"),
		legendKeyLine("i", "legend"),
		legendKeyLine("esc", "back / close"),
		legendKeyLine("q", "quit"),
	)
}

func legendLine(mark string, color lipgloss.Color, meaning string) string {
	glyph := lipgloss.NewStyle().Foreground(color).Bold(true).Width(4).Render(mark)
	return glyph + " " + meaning
}

func legendKeyLine(key, meaning string) string {
	glyph := lipgloss.NewStyle().Foreground(badgeWhite).Bold(true).Width(legendKeyWidth).Render(key)
	return glyph + " " + meaning
}
