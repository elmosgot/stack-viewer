package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func loadEntriesCmd(repo string) tea.Cmd {
	return func() tea.Msg {
		stack, err := source.BuildStack(repo)
		return stackMsg{stack: stack, err: err}
	}
}

func loadFilesCmd(repo string, entry source.Entry, seq uint64) tea.Cmd {
	return func() tea.Msg {
		files, err := source.ListFiles(repo, entry)
		return filesMsg{seq: seq, files: files, err: err}
	}
}

// beginLoadFiles bumps filesSeq, clears stale panes, and starts ListFiles.
func (model Model) beginLoadFiles(entry source.Entry) (Model, tea.Cmd) {
	model.filesSeq++
	model.files = nil
	model.diffRows = nil
	model.diffStub = ""
	model.changeBlockIdx = -1
	model.clearDiffFind()
	model.clearCrossPeer()
	model.moves = moves.Index{}
	model.movesState = ""
	model.pendingLand = nil
	model.clearMoveStack()
	model.loading = true
	return model, loadFilesCmd(model.repo, entry, model.filesSeq)
}

func loadDiffCmd(repo string, entry source.Entry, info source.FileInfo, seq uint64, force bool, policy string) tea.Cmd {
	return func() tea.Msg {
		bodies, err := source.LoadBodies(repo, entry, info)
		if err != nil {
			return diffMsg{seq: seq, err: err}
		}
		bodies = source.PrepareBodies(bodies)
		if force {
			bodies.Stub = source.StubForForced(bodies)
		} else {
			bodies.Stub = source.StubFor(bodies)
		}
		if bodies.Stub != "" {
			return diffMsg{seq: seq, stub: source.FormatStubHint(bodies.Stub)}
		}
		if policy == "" {
			policy = wsTrim
		}
		result, err := diff.Compare(bodies.Before, bodies.After, policy)
		if err != nil {
			return diffMsg{seq: seq, err: err}
		}
		return diffMsg{seq: seq, rows: result.Rows}
	}
}

func (model Model) loadSelectedDiff() (Model, tea.Cmd) {
	return model.loadSelectedDiffForced(false)
}

func (model Model) loadSelectedDiffForced(force bool) (Model, tea.Cmd) {
	entry := model.selectedEntry()
	files := model.filteredFiles()
	if entry.ID == "" || !entry.Available {
		return model, nil
	}
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return model, nil
	}
	model.forceOpen = force
	model.preserveDiffView = false
	model.diffRows = nil
	model.diffStub = ""
	model.diffScroll = 0
	model.rightOffset = 0
	model.diffColOffset = 0
	model.changeBlockIdx = -1
	model.clearDiffFind()
	model.clearCrossPeer()
	model.diffSeq++
	return model, loadDiffCmd(
		model.repo, entry, files[model.fileIdx], model.diffSeq, force, model.whitespacePolicy(),
	)
}

// reloadDiffForPolicy re-compares the current file without resetting scroll or force-open.
func (model Model) reloadDiffForPolicy() (Model, tea.Cmd) {
	entry := model.selectedEntry()
	files := model.filteredFiles()
	if entry.ID == "" || !entry.Available {
		return model, nil
	}
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return model, nil
	}
	model.preserveDiffView = true
	model.clearDiffFind()
	model.clearCrossPeer()
	model.diffSeq++
	model.loading = true
	return model, loadDiffCmd(
		model.repo, entry, files[model.fileIdx], model.diffSeq, model.forceOpen, model.whitespacePolicy(),
	)
}
