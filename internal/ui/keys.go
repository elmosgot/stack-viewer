package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func (model Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.findActive {
		return model.onFindKey(msg)
	}
	if model.gotoActive {
		return model.onGotoKey(msg)
	}
	key := msg.String()
	if group, ok := groupFromKey(key); ok {
		return model.setGroup(group)
	}
	switch key {
	case "esc":
		return model.onEscKey()
	case "q", "ctrl+c":
		return model, tea.Quit
	case "tab":
		model.focus = nextFocus(model.focus)
		return model, nil
	case "up", "k":
		return model.move(-1)
	case "down", "j":
		return model.move(1)
	case "alt+up":
		return model.onSideScrollKey(-1, false)
	case "alt+down":
		return model.onSideScrollKey(1, false)
	case "alt+shift+up":
		return model.onSideScrollKey(-1, true)
	case "alt+shift+down":
		return model.onSideScrollKey(1, true)
	case "=":
		return model.onRealignKey()
	case "n":
		return model.jumpNextBlock()
	case "p":
		return model.jumpPrevBlock()
	case ">":
		return model.jumpFind(1)
	case "<":
		return model.jumpFind(-1)
	case "]":
		return model.jumpFile(1)
	case "[":
		return model.jumpFile(-1)
	case "f":
		return model.openFind()
	case "g":
		return model.openGoto()
	case "m":
		return model.jumpMoved()
	case "o":
		return model.onForceOpenKey()
	case "e":
		return model.onExpandKey()
	case "u":
		return model.onUnifiedKey()
	case "w":
		return model.onWhitespaceKey()
	case "r":
		model.loading = true
		return model, loadEntriesCmd(model.repo)
	}
	return model, nil
}

func (model Model) onForceOpenKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff || model.diffStub == "" {
		return model, nil
	}
	model.loading = true
	return model.loadSelectedDiffForced(true)
}

func (model Model) onExpandKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff || len(model.diffRows) == 0 || model.diffStub != "" {
		return model, nil
	}
	model.expandUnchanged = !model.expandUnchanged
	return model.resyncDiffCursor(), nil
}

func (model Model) onUnifiedKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff || len(model.diffRows) == 0 || model.diffStub != "" {
		return model, nil
	}
	model.unified = !model.unified
	model.rightOffset = 0
	return model.resyncDiffCursor(), nil
}

func (model Model) onWhitespaceKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	model.wsPolicy = nextWhitespacePolicy(model.whitespacePolicy())
	model.status = whitespaceLabel(model.wsPolicy)
	model.loading = true
	next, cmd := model.loadSelectedDiff()
	entry := next.selectedEntry()
	files := next.filteredFiles()
	if entry.Available && len(files) > 0 {
		next.movesSeq++
		next.movesState = "indexing moves…"
		indexCmd := indexMovesCmd(next.repo, entry, next.files, next.movesSeq, next.whitespacePolicy())
		return next, tea.Batch(cmd, indexCmd)
	}
	return next, cmd
}

func (model Model) resyncDiffCursor() Model {
	display := model.diffDisplay()
	starts := diff.ChangeBlockStarts(display)
	if len(starts) == 0 {
		model.changeBlockIdx = -1
		model.diffScroll = clampScroll(model.diffScroll, len(display), model.diffVisibleRows())
	} else {
		if model.changeBlockIdx < 0 {
			model.changeBlockIdx = 0
		}
		if model.changeBlockIdx >= len(starts) {
			model.changeBlockIdx = len(starts) - 1
		}
		model.diffScroll = scrollToChangeBlock(
			model.diffScroll, starts[model.changeBlockIdx], len(display), model.diffVisibleRows(),
		)
	}
	return model.alignPeerToBlock()
}

func nextFocus(focus focusPane) focusPane {
	switch focus {
	case focusSources:
		return focusFiles
	case focusFiles:
		return focusDiff
	default:
		return focusSources
	}
}
