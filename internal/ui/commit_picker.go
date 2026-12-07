package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type commitPicker struct {
	branch   string
	base     string
	commits  []source.Commit
	selected map[string]bool
	filter   string
	all      bool
	idx      int
	scroll   int
	findOn   bool
}

func (model Model) openCommitPicker(branch string) (tea.Model, tea.Cmd) {
	base := model.stack.Root
	node := findStackNode(model.stack.Nodes, branch)
	if node != nil && node.Parent != "" {
		base = node.Parent
	}
	// Root (or tip==base) has an empty range; show full history by default.
	all := branch == model.stack.Root || base == "" || base == branch
	picker := &commitPicker{
		branch: branch, base: base, all: all,
		selected: make(map[string]bool),
	}
	model.commitPicker = picker
	model.focus = focusSources
	model.status = "space toggle · enter apply · a all history · esc cancel"
	return model, model.reloadCommitPicker()
}

func (model Model) reloadCommitPicker() tea.Cmd {
	picker := model.commitPicker
	if picker == nil {
		return nil
	}
	branch, base, all := picker.branch, picker.base, picker.all
	return func() tea.Msg {
		commits, err := source.ListCommits(model.repo, base, branch, all)
		return commitListMsg{commits: commits, err: err}
	}
}

type commitListMsg struct {
	commits []source.Commit
	err     error
}

func (model Model) onCommitList(msg commitListMsg) (tea.Model, tea.Cmd) {
	if model.commitPicker == nil {
		return model, nil
	}
	if msg.err != nil {
		model.status = msg.err.Error()
		return model, nil
	}
	model.commitPicker.commits = msg.commits
	model.commitPicker.idx = 0
	model.commitPicker.scroll = 0
	return model, nil
}

func (model Model) closeCommitPicker() Model {
	model.commitPicker = nil
	model.status = ""
	return model
}

func (model Model) onCommitPickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	picker := model.commitPicker
	if picker == nil {
		return model, nil
	}
	if picker.findOn {
		return model.onCommitPickerFindKey(msg)
	}
	switch msg.String() {
	case keyEsc:
		return model.closeCommitPicker(), nil
	case "f":
		picker.findOn = true
		return model, nil
	case "a":
		picker.all = !picker.all
		return model, model.reloadCommitPicker()
	case " ":
		commits := picker.filtered()
		if picker.idx >= 0 && picker.idx < len(commits) {
			sha := commits[picker.idx].SHA
			if picker.selected[sha] {
				delete(picker.selected, sha)
			} else {
				picker.selected[sha] = true
			}
		}
		return model, nil
	case keyEnter:
		return model.applyCommitPicker()
	case "up", "k":
		if picker.idx > 0 {
			picker.idx--
		}
		return model, nil
	case "down", "j":
		if picker.idx < len(picker.filtered())-1 {
			picker.idx++
		}
		return model, nil
	}
	return model, nil
}

func (model Model) onCommitPickerFindKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	picker := model.commitPicker
	switch msg.String() {
	case keyEsc:
		picker.findOn = false
		picker.filter = ""
		return model, nil
	case keyEnter:
		picker.findOn = false
		return model, nil
	case keyBackspace:
		if len(picker.filter) > 0 {
			picker.filter = picker.filter[:len(picker.filter)-1]
		}
		return model, nil
	}
	if msg.Type == tea.KeyRunes {
		picker.filter += string(msg.Runes)
	}
	return model, nil
}

func (model Model) applyCommitPicker() (tea.Model, tea.Cmd) {
	picker := model.commitPicker
	if picker == nil {
		return model, nil
	}
	var shas []string
	for _, c := range picker.commits {
		if picker.selected[c.SHA] {
			shas = append(shas, c.SHA)
		}
	}
	if len(shas) == 0 {
		model.status = "select at least one commit"
		return model, nil
	}
	entry := source.CommitsEntry(shas)
	if model.commitSelections == nil {
		model.commitSelections = make(map[string]source.Entry)
	}
	model.commitSelections[picker.branch] = entry
	model.expanded[picker.branch] = true
	model = model.closeCommitPicker()
	rows := model.sourceRows()
	model.entryIdx = indexOfSourceRow(rows, entry)
	if model.entryIdx < 0 {
		model.entryIdx = firstSelectableRow(rows)
	}
	model.syncAllScroll()
	model.loading = true
	conflicts := source.CommitConflicts(model.repo, entry.ID)
	cmd := loadFilesCmd(model.repo, entry)
	if len(conflicts) > 0 {
		model.status = fmt.Sprintf(
			"%d commits skipped (conflict): %s",
			len(conflicts), strings.Join(conflicts, ", "),
		)
	} else {
		model.status = ""
	}
	return model, cmd
}

func (p *commitPicker) filtered() []source.Commit {
	if p.filter == "" {
		return p.commits
	}
	out := make([]source.Commit, 0)
	for _, c := range p.commits {
		hay := c.SHA + " " + c.Subject + " " + c.Author
		if containsFold(hay, p.filter) {
			out = append(out, c)
		}
	}
	return out
}

func (model Model) renderCommitPicker(width, height int) string {
	picker := model.commitPicker
	visibleRows := paneListRows(height)
	innerW := paneInnerWidth(width)
	commits := picker.filtered()
	picker.scroll = ensureScroll(picker.scroll, picker.idx, visibleRows, len(commits))
	window := windowSlice(commits, picker.scroll, visibleRows)
	lines := make([]string, 0, len(window))
	for i, c := range window {
		abs := picker.scroll + i
		mark := " "
		if picker.selected[c.SHA] {
			mark = "*"
		}
		label := fmt.Sprintf("%s %s %s %s", mark, short7(c.SHA), c.Date, c.Subject)
		state := rowNormal
		if abs == picker.idx {
			state = rowFocused
		}
		lines = append(lines, listLine(state, label, innerW))
	}
	if len(lines) == 0 {
		lines = []string{mutedStyle.Render("(no commits)")}
	}
	title := fmt.Sprintf("Commits · %s", picker.branch)
	if picker.all {
		title += " · all"
	}
	if picker.findOn {
		title += " · filter: " + picker.filter
	}
	return wrapPane(title, lines, width, height, true)
}

func short7(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func findStackNode(nodes []*source.StackNode, branch string) *source.StackNode {
	for _, n := range nodes {
		if n.Branch == branch {
			return n
		}
		if child := findStackNode(n.Children, branch); child != nil {
			return child
		}
	}
	return nil
}
