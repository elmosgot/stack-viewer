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
	if model.legendActive {
		model.legendScroll = 0
	}
	return model, nil
}

func (model Model) scrollLegend(delta int) Model {
	layout := legendLayout(model.width, model.height, model.legendScroll+delta)
	model.legendScroll = layout.scroll
	return model
}

func (model Model) renderLegendOverlay(base string) string {
	dimmed := dimFrame(base, model.width, model.height)
	return placeOverlay(dimmed, legendBox(model.width, model.height, model.legendScroll), model.width, model.height)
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

func legendScrollableLines(innerW int) []string {
	sources := legendSourcesColumn()
	diff := legendDiffColumn()
	hotkeys := legendHotkeysColumn()
	gap := strings.Repeat(" ", 3)
	three := lipgloss.JoinHorizontal(lipgloss.Top, sources, gap, diff, gap, hotkeys)
	var cols string
	switch {
	case lipgloss.Width(three) <= innerW:
		cols = three
	default:
		top := lipgloss.JoinHorizontal(lipgloss.Top, sources, gap, diff)
		if lipgloss.Width(top) <= innerW {
			cols = lipgloss.JoinVertical(lipgloss.Left, top, "", hotkeys)
		} else {
			cols = lipgloss.JoinVertical(lipgloss.Left, sources, "", diff, "", hotkeys)
		}
	}
	body := lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Legend"),
		"",
		cols,
	)
	return strings.Split(body, "\n")
}

// Vertical chrome around the scrollable legend window:
// border (2) + Padding(1, …) (2) + blank line + footer (2).
const legendChromeV = 6

// Horizontal chrome: border (2) + Padding(…, 2) (4).
const legendChromeH = 6

func legendMaxBoxHeight(termHeight int) int {
	maxBox := termHeight - 2 // 1-line margin when centered
	if maxBox < legendChromeV+1 {
		maxBox = termHeight
	}
	if maxBox < legendChromeV+1 {
		maxBox = legendChromeV + 1
	}
	return maxBox
}

func legendMaxBoxWidth(termWidth int) int {
	maxBox := termWidth - 2
	if maxBox < legendChromeH+10 {
		maxBox = termWidth
	}
	if maxBox < legendChromeH+1 {
		maxBox = legendChromeH + 1
	}
	return maxBox
}

func legendInnerBudget(termHeight int) int {
	inner := legendMaxBoxHeight(termHeight) - legendChromeV
	if inner < 1 {
		inner = 1
	}
	return inner
}

func fitLegendBodyWidth(body string, innerW int) string {
	if innerW < 1 {
		return body
	}
	lines := strings.Split(body, "\n")
	out := make([]string, len(lines))
	for i, ln := range lines {
		if lipgloss.Width(ln) <= innerW {
			out[i] = ln
			continue
		}
		out[i] = lipgloss.NewStyle().MaxWidth(innerW).Render(ln)
	}
	return strings.Join(out, "\n")
}

type legendView struct {
	scroll      int
	window      []string
	moreAbove   bool
	moreBelow   bool
	pageSize    int
	needsScroll bool
}

func legendInnerWidth(termWidth int) int {
	innerW := legendMaxBoxWidth(termWidth) - legendChromeH
	if innerW < 1 {
		return 1
	}
	return innerW
}

func legendLayout(termWidth, termHeight, scroll int) legendView {
	lines := legendScrollableLines(legendInnerWidth(termWidth))
	inner := legendInnerBudget(termHeight)
	if len(lines) <= inner {
		return legendView{window: lines, pageSize: len(lines)}
	}
	// Clamp against the smallest content window (both cues) so the last lines
	// stay reachable; then grow the window when a cue is not needed.
	minContent := inner - 2
	if minContent < 1 {
		minContent = 1
	}
	scroll = clampScroll(scroll, len(lines), minContent)
	moreAbove := scroll > 0
	moreBelow := scroll+minContent < len(lines)
	cues := 0
	if moreAbove {
		cues++
	}
	if moreBelow {
		cues++
	}
	contentH := inner - cues
	if contentH < 1 {
		contentH = 1
	}
	end := scroll + contentH
	if end > len(lines) {
		end = len(lines)
	}
	moreBelow = end < len(lines)
	// If growing cleared the below cue, reclaim that row once.
	if moreAbove && !moreBelow {
		contentH = inner - 1
		end = scroll + contentH
		if end > len(lines) {
			end = len(lines)
		}
		moreBelow = end < len(lines)
	}
	return legendView{
		scroll:      scroll,
		window:      lines[scroll:end],
		moreAbove:   moreAbove,
		moreBelow:   moreBelow,
		pageSize:    contentH,
		needsScroll: true,
	}
}

func legendBox(termWidth, termHeight, scroll int) string {
	layout := legendLayout(termWidth, termHeight, scroll)
	var window []string
	if layout.moreAbove {
		window = append(window, mutedStyle.Render("↑ more above"))
	}
	window = append(window, layout.window...)
	if layout.moreBelow {
		window = append(window, mutedStyle.Render("↓ more below"))
	}
	footer := mutedStyle.Render("i or esc to close")
	if layout.needsScroll {
		footer = mutedStyle.Render("↑↓ scroll · i or esc to close")
	}
	body := strings.Join(append(append([]string{}, window...), "", footer), "\n")
	body = fitLegendBodyWidth(body, legendInnerWidth(termWidth))
	// Size content to the box; avoid MaxWidth/MaxHeight so lipgloss does not
	// clip the border to satisfy a too-tight cap.
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(1, 2).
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
