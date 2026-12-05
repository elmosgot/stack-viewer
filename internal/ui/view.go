package ui

import (
	"fmt"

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
	header := titleStyle.Render("stack-viewer") + "  " + mutedStyle.Render(model.repo)
	footer := model.renderFooter()
	help := helpStyle.Render(
		"↑↓ move/scroll · tab focus · n/p block · e expand · u view · w whitespace · ]/[ file · f filter/find · </> find · m moved · o open large · esc back · g goto/PR · F1–F4 group · r refresh · q quit",
	)
	frame := lipgloss.JoinVertical(lipgloss.Left, header, body, footer, help)
	return padFrame(frame, model.width, model.height)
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
		return mutedStyle.Render("loading…")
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
		"%s · %d sources · %d files · focus %s",
		model.group.title(),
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
