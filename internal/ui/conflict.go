package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type conflictResolveMsg struct {
	path string
	err  error
}

func (model Model) selectedConflictPath() (string, bool) {
	if model.focus != focusFiles && model.focus != focusDiff {
		return "", false
	}
	info := model.selectedFile()
	if info.Path == "" || info.Status != source.StatusConflict {
		return "", false
	}
	return info.Path, true
}

func (model Model) onConflictResolveKey(key string) (tea.Model, tea.Cmd, bool) {
	var how source.ConflictResolve
	switch key {
	case "1":
		how = source.ConflictOurs
	case "2":
		how = source.ConflictTheirs
	case "3":
		how = source.ConflictBoth
	default:
		return model, nil, false
	}
	path, ok := model.selectedConflictPath()
	if !ok {
		return model, nil, false
	}
	repo := model.repo
	model.loading = true
	model.status = ""
	return model, func() tea.Msg {
		err := source.ResolveConflict(repo, path, how)
		return conflictResolveMsg{path: path, err: err}
	}, true
}

func (model Model) onConflictResolve(msg conflictResolveMsg) (tea.Model, tea.Cmd) {
	model.loading = false
	if msg.err != nil {
		model.errMsg = msg.err.Error()
		return model, nil
	}
	model.errMsg = ""
	model.status = "resolved " + msg.path
	entry := model.selectedEntry()
	if entry.ID == "" {
		return model, nil
	}
	return model, loadFilesCmd(model.repo, entry)
}
