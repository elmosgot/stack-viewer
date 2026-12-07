package ui

import (
	"github.com/charmbracelet/lipgloss"
)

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
		legendKeyLine("u", "split / unified / inline"),
		legendKeyLine("drag", "select text"),
		legendKeyLine("y", "copy selection"),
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
