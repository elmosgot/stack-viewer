package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) onActionKey(key string) (tea.Model, tea.Cmd) {
	if next, cmd, handled := model.onConflictResolveKey(key); handled {
		return next, cmd
	}
	switch key {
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
	case "c":
		return model.onCommitsKey()
	case "b":
		return model.jumpLinked()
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
		return model, tea.Batch(loadEntriesCmd(model.repo), model.spinner.Tick)
	case "i":
		return model.toggleLegend()
	default:
		return model, nil
	}
}

func (model Model) onCommitsKey() (tea.Model, tea.Cmd) {
	if model.focus != focusSources {
		return model, nil
	}
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	row := rows[model.entryIdx]
	branch := row.nodeKey
	if branch == "" && row.entry.Kind == source.KindBranch {
		branch = row.entry.ID
	}
	if branch == "" {
		return model, nil
	}
	return model.openCommitPicker(branch)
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
	scroll := model.diffScroll
	model.viewMode = model.viewMode.next()
	model.clearSelection()
	model.rightOffset = 0 // side desync only applies to side-by-side
	displayLen := len(model.diffDisplay())
	model.diffScroll = clampScroll(scroll, displayLen, model.diffVisibleRows())
	model.syncChangeBlockIdx()
	return model.alignPeerToBlock(), nil
}

func (model Model) onWhitespaceKey() (tea.Model, tea.Cmd) {
	if model.focus != focusDiff {
		return model, nil
	}
	model.wsPolicy = nextWhitespacePolicy(model.whitespacePolicy())
	model.status = whitespaceLabel(model.wsPolicy)
	next, cmd := model.reloadDiffForPolicy()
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

func prevFocus(focus focusPane) focusPane {
	switch focus {
	case focusSources:
		return focusDiff
	case focusFiles:
		return focusSources
	default:
		return focusFiles
	}
}
