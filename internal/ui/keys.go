package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) onKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if model.legendActive {
		return model.onLegendKey(msg)
	}
	if model.findActive {
		return model.onFindKey(msg)
	}
	if model.gotoActive {
		return model.onGotoKey(msg)
	}
	if model.commitPicker != nil {
		return model.onCommitPickerKey(msg)
	}
	key := msg.String()
	if key == keyEsc && model.hasSelection() {
		model.clearSelection()
		return model, nil
	}
	if key == "y" && model.hasSelection() {
		return model.copySelection()
	}
	if jump, ok := jumpFromKey(key); ok {
		return model.applyJumpKey(jump)
	}
	if next, cmd, handled := model.onNavKey(key); handled {
		return next, cmd
	}
	return model.onActionKey(key)
}

func (model Model) onLegendKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "i", keyEsc:
		return model.toggleLegend()
	case "up", "k":
		return model.scrollLegend(-1), nil
	case "down", "j":
		return model.scrollLegend(1), nil
	case "pgup":
		page := legendLayout(model.width, model.height, model.legendScroll).pageSize
		if page < 1 {
			page = 1
		}
		return model.scrollLegend(-page), nil
	case "pgdown":
		page := legendLayout(model.width, model.height, model.legendScroll).pageSize
		if page < 1 {
			page = 1
		}
		return model.scrollLegend(page), nil
	case "q", "ctrl+c":
		return model, tea.Quit
	default:
		return model, nil
	}
}

func (model Model) applyJumpKey(jump func(Model) Model) (tea.Model, tea.Cmd) {
	model = jump(model)
	rows := model.sourceRows()
	if model.entryIdx < 0 || model.entryIdx >= len(rows) {
		return model, nil
	}
	return model.loadRowEntry(rows[model.entryIdx])
}

func (model Model) onNavKey(key string) (tea.Model, tea.Cmd, bool) {
	switch key {
	case keyEsc:
		next, cmd := model.onEscKey()
		return next, cmd, true
	case "q", "ctrl+c":
		return model, tea.Quit, true
	case "tab":
		model.focus = nextFocus(model.focus)
		return model, nil, true
	case "shift+tab":
		model.focus = prevFocus(model.focus)
		return model, nil, true
	case "up", "k":
		next, cmd := model.move(-1)
		return next, cmd, true
	case "down", "j":
		next, cmd := model.move(1)
		return next, cmd, true
	case "right", "l":
		return model.onHorizNavKey(1)
	case "left", "h":
		return model.onHorizNavKey(-1)
	case "alt+up":
		next, cmd := model.onSideScrollKey(-1, false)
		return next, cmd, true
	case "alt+down":
		next, cmd := model.onSideScrollKey(1, false)
		return next, cmd, true
	case "alt+shift+up":
		next, cmd := model.onSideScrollKey(-1, true)
		return next, cmd, true
	case "alt+shift+down":
		next, cmd := model.onSideScrollKey(1, true)
		return next, cmd, true
	case "=":
		next, cmd := model.onRealignKey()
		return next, cmd, true
	case "+", "-":
		return model.onResizeKey(key)
	default:
		return model, nil, false
	}
}

func (model Model) onResizeKey(key string) (tea.Model, tea.Cmd, bool) {
	if model.focus != focusSources && model.focus != focusFiles {
		return model, nil, true
	}
	delta := leftResizeStep
	if key == "-" {
		delta = -leftResizeStep
	}
	return model.resizeLeft(delta), nil, true
}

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
