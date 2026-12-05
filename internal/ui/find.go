package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func (model Model) openFind() (tea.Model, tea.Cmd) {
	model.gotoActive = false
	model.gotoInput = ""
	model.findActive = true
	model.status = ""
	switch model.focus {
	case focusSources:
		model.findInput = model.sourceFilter
	case focusFiles:
		model.findInput = model.fileFilter
	default:
		model.findInput = model.diffFind
	}
	return model.applyFindInput()
}

func (model Model) onFindKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return model.clearFindPrompt()
	case "enter":
		model.findActive = false
		return model, nil
	case "backspace":
		if len(model.findInput) > 0 {
			model.findInput = model.findInput[:len(model.findInput)-1]
		}
		return model.applyFindInput()
	}
	if msg.Type == tea.KeyRunes {
		model.findInput += string(msg.Runes)
		return model.applyFindInput()
	}
	return model, nil
}

func (model Model) clearFindPrompt() (tea.Model, tea.Cmd) {
	model.findActive = false
	model.findInput = ""
	switch model.focus {
	case focusSources:
		model.sourceFilter = ""
		return model.afterSourceFilterChange()
	case focusFiles:
		model.fileFilter = ""
		return model.afterFileFilterChange()
	default:
		model.diffFind = ""
		model.findMatchIdx = -1
		model.status = ""
		return model, nil
	}
}

func (model Model) applyFindInput() (tea.Model, tea.Cmd) {
	switch model.focus {
	case focusSources:
		model.sourceFilter = model.findInput
		return model.afterSourceFilterChange()
	case focusFiles:
		model.fileFilter = model.findInput
		return model.afterFileFilterChange()
	default:
		model.diffFind = model.findInput
		return model.syncDiffFind(true), nil
	}
}

func (model Model) filteredEntries() []source.Entry {
	entries := model.visibleEntries()
	if model.sourceFilter == "" {
		return entries
	}
	out := make([]source.Entry, 0, len(entries))
	for _, entry := range entries {
		if containsFold(entry.Label, model.sourceFilter) {
			out = append(out, entry)
		}
	}
	return out
}

func (model Model) filteredFiles() []source.FileInfo {
	if model.fileFilter == "" {
		return model.files
	}
	out := make([]source.FileInfo, 0, len(model.files))
	for _, file := range model.files {
		if containsFold(file.Path, model.fileFilter) {
			out = append(out, file)
		}
	}
	return out
}

func containsFold(text, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(query))
}
