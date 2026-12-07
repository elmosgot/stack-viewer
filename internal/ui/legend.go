package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
