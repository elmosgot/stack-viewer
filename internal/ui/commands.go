package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/source"
)

func loadEntriesCmd(repo string) tea.Cmd {
	return func() tea.Msg {
		entries, err := source.ListEntries(repo)
		return entriesMsg{entries: entries, err: err}
	}
}

func loadFilesCmd(repo string, entry source.Entry) tea.Cmd {
	return func() tea.Msg {
		files, err := source.ListFiles(repo, entry)
		return filesMsg{files: files, err: err}
	}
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
			policy = "trim"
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
	entries := model.filteredEntries()
	files := model.filteredFiles()
	if model.entryIdx < 0 || model.entryIdx >= len(entries) {
		return model, nil
	}
	if model.fileIdx < 0 || model.fileIdx >= len(files) {
		return model, nil
	}
	entry := entries[model.entryIdx]
	if !entry.Available {
		return model, nil
	}
	model.forceOpen = force
	model.diffRows = nil
	model.diffStub = ""
	model.diffScroll = 0
	model.rightOffset = 0
	model.changeBlockIdx = -1
	model.clearDiffFind()
	model.clearCrossPeer()
	model.diffSeq++
	return model, loadDiffCmd(
		model.repo, entry, files[model.fileIdx], model.diffSeq, force, model.whitespacePolicy(),
	)
}
