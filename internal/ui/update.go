package ui

import (
	"strconv"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

// Init starts loading sources.
func (model Model) Init() tea.Cmd {
	return tea.Batch(loadEntriesCmd(model.repo), model.spinner.Tick)
}

// Update handles Bubble Tea messages.
func (model Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		model.width = msg.Width
		model.height = msg.Height
		model.clearSelection()
		model.syncAllScroll()
		model = model.scrollDiff(0)
		return model, nil
	case copiedMsg:
		model.status = "copied " + strconv.Itoa(msg.n) + " chars"
		return model, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		model.spinner, cmd = model.spinner.Update(msg)
		if !model.loading {
			return model, nil
		}
		return model, cmd
	case stackMsg:
		return model.onStack(msg)
	case filesMsg:
		return model.onFiles(msg)
	case conflictResolveMsg:
		return model.onConflictResolve(msg)
	case diffMsg:
		return model.onDiff(msg)
	case crossPeerMsg:
		return model.onCrossPeer(msg)
	case movesProgressMsg:
		return model.onMovesProgress(msg)
	case movesMsg:
		return model.onMoves(msg)
	case gotoPRMsg:
		return model.onGotoPR(msg)
	case commitListMsg:
		return model.onCommitList(msg)
	case tea.MouseMsg:
		return model.onMouse(msg)
	case tea.KeyMsg:
		return model.onKey(msg)
	}
	return model, nil
}

func (model Model) onStack(msg stackMsg) (tea.Model, tea.Cmd) {
	model.loading = false
	if msg.err != nil {
		model.errMsg = msg.err.Error()
		return model, nil
	}
	model.stack = msg.stack
	model.stackLoaded = true
	if model.expanded == nil {
		model.expanded = make(map[string]bool)
	}
	if model.commitSelections == nil {
		model.commitSelections = make(map[string]source.Entry)
	}
	rows := model.sourceRows()
	model.entryIdx = firstSelectableRow(rows)
	model.entryScroll = 0
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.clearDiffFind()
	model.errMsg = ""
	model.syncAllScroll()
	if model.entryIdx < 0 {
		model.status = "no sources"
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		return model, nil
	}
	entry := rows[model.entryIdx].entry
	if !entry.Available {
		model.files = nil
		model.diffRows = nil
		model.changeBlockIdx = -1
		model.status = entry.Reason
		return model, nil
	}
	return model.beginLoadFiles(entry)
}

func (model Model) onFiles(msg filesMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.filesSeq {
		return model, nil
	}
	model.loading = false
	if msg.err != nil {
		return model.onFilesError(msg.err), nil
	}
	model.files = msg.files
	model.moves = moves.Index{}
	model.movesState = ""
	model.pendingLand = nil
	model.clearMoveStack()
	files := model.filteredFiles()
	model.fileIdx = 0
	model.fileRowIdx = -1
	if len(files) == 0 && model.fileFilter != "" {
		return model.onFilesNoMatches(), nil
	}
	model.fileScroll = 0
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.expandUnchanged = false
	model.clearDiffFind()
	model.errMsg = ""
	model.status = ""
	if len(files) == 0 {
		model.diffRows = nil
		model.diffStub = ""
		model.syncAllScroll()
		return model, nil
	}
	model.focusFirstDisplayedFile()
	model.syncAllScroll()
	entry := model.selectedEntry()
	model.movesSeq++
	model.movesState = "indexing moves…"
	indexCmd := indexMovesCmd(model.repo, entry, model.files, model.movesSeq, model.whitespacePolicy())
	model.loading = true
	model, loadCmd := model.loadSelectedDiff()
	return model, tea.Batch(loadCmd, indexCmd)
}

func (model Model) onFilesError(err error) Model {
	model.errMsg = err.Error()
	model.files = nil
	model.diffRows = nil
	model.changeBlockIdx = -1
	model.moves = moves.Index{}
	model.movesState = ""
	model.clearMoveStack()
	return model
}

func (model Model) onFilesNoMatches() Model {
	model.diffRows = nil
	model.diffStub = ""
	model.clearDiffFind()
	model.status = statusNoMatches
	model.syncAllScroll()
	return model
}
