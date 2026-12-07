package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the TUI.
func (model Model) View() string {
	if model.width == 0 {
		return "loading..."
	}
	leftW, rightW := model.paneWidths()
	bodyH := model.bodyHeight()
	left := model.renderLeft(leftW, bodyH)
	right := model.renderDiffPane(rightW, bodyH)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	header := formatAppHeader(model.repo, model.selectedSourceLabel(), model.width)
	footer := model.renderFooter()
	help := helpStyle.Render(helpLine())
	frame := lipgloss.JoinVertical(lipgloss.Left, header, body, footer, help)
	framed := padFrame(frame, model.width, model.height)
	framed = model.applySelectionHighlight(framed)
	if model.legendActive {
		return model.renderLegendOverlay(framed)
	}
	return framed
}

func (model Model) selectedSourceLabel() string {
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return ""
	}
	row := rows[model.entryIdx]
	if row.nodeKey != "" {
		return row.nodeKey
	}
	if row.entry.Label != "" {
		return row.entry.Label
	}
	return row.label
}

func formatAppHeader(repo, selected string, width int) string {
	const app = "stack-viewer"
	const gap = "  "
	appPart := titleStyle.Render(app)
	if width <= 0 {
		if selected == "" {
			return appPart + gap + mutedStyle.Render(repo)
		}
		return appPart + gap + mutedStyle.Render(repo) + gap + titleStyle.Render(selected)
	}
	fixed := lipgloss.Width(app) + lipgloss.Width(gap)
	remain := width - fixed
	if remain < 4 {
		return truncate(appPart, width)
	}
	if selected == "" {
		return appPart + gap + mutedStyle.Render(truncate(repo, remain))
	}
	selBudget := remain / 2
	if selBudget < 8 {
		selBudget = 8
	}
	if selBudget > remain-4 {
		selBudget = remain - 4
	}
	if selBudget < 1 {
		selBudget = 1
	}
	sel := truncate(selected, selBudget)
	repoBudget := remain - lipgloss.Width(sel) - lipgloss.Width(gap)
	if repoBudget < 4 {
		repoBudget = 4
		sel = truncate(selected, remain-repoBudget-lipgloss.Width(gap))
	}
	parts := []string{appPart, mutedStyle.Render(truncate(repo, repoBudget)), titleStyle.Render(sel)}
	return strings.Join(parts, gap)
}

func helpLine() string {
	return "↑↓ move/scroll · tab focus · →/← expand · +/- resize · b link · c commits · " +
		"n/p block · e expand · u view · w whitespace · ]/[ file · f filter/find · " +
		"</> find · m moved · o open large · drag select · y copy · esc back · g goto/PR · " +
		"F1 local · F2 current · i legend · r refresh · q quit"
}

func padFrame(frame string, width, height int) string {
	style := lipgloss.NewStyle().Width(width).Height(height).MaxWidth(width).MaxHeight(height)
	return style.Render(frame)
}

func (model Model) renderFooter() string {
	if model.findActive {
		prefix := "Filter: "
		if model.focus == focusDiff {
			prefix = "Find: "
		}
		return titleStyle.Render(prefix + model.findInput)
	}
	if model.gotoActive {
		prefix := "Go to line: "
		if model.gotoPR {
			prefix = "Go to PR: "
		}
		return titleStyle.Render(prefix + model.gotoInput)
	}
	if model.errMsg != "" {
		return errStyle.Render(model.errMsg)
	}
	if model.loading {
		return mutedStyle.Render(model.loadingLabel())
	}
	if _, ok := model.selectedConflictPath(); ok && model.status == "" {
		return mutedStyle.Render("1 ours · 2 theirs · 3 both · then refresh")
	}
	if model.movesState != "" {
		return mutedStyle.Render(model.movesState)
	}
	if findStatus := model.findStatusText(); findStatus != "" && model.status == "" {
		return mutedStyle.Render(findStatus)
	}
	if (len(model.moveStack) > 0 || model.crossPeer != nil) && model.status == "" {
		if movedStatus := model.movedStatusText(); movedStatus != "" {
			return mutedStyle.Render(movedStatus + " · esc back")
		}
		return mutedStyle.Render("esc back")
	}
	if movedStatus := model.movedStatusText(); movedStatus != "" && model.status == "" {
		return mutedStyle.Render(movedStatus)
	}
	if model.status != "" {
		return mutedStyle.Render(model.status)
	}
	return mutedStyle.Render(fmt.Sprintf(
		"stack · %d sources · %d files · focus %s",
		len(model.filteredEntries()),
		len(model.filteredFiles()),
		focusName(model.focus),
	))
}

func focusName(focus focusPane) string {
	switch focus {
	case focusSources:
		return "sources"
	case focusFiles:
		return "files"
	default:
		return "diff"
	}
}
