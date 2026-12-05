package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/diff"
	"github.com/elmosgot/stack-viewer/internal/moves"
	"github.com/elmosgot/stack-viewer/internal/source"
)

type crossPeerMsg struct {
	seq      uint64
	path     string
	status   source.Status
	rows     []diff.Row
	holdLeft bool
	fromLine int
	landLine int
	landSide moves.Side
	err      error
}

func loadCrossPeerCmd(
	repo string,
	entry source.Entry,
	info source.FileInfo,
	seq uint64,
	holdLeft bool,
	fromLine int,
	land moves.Target,
	force bool,
	policy string,
) tea.Cmd {
	return func() tea.Msg {
		bodies, err := source.LoadBodies(repo, entry, info)
		if err != nil {
			return crossPeerMsg{seq: seq, err: err}
		}
		bodies = source.PrepareBodies(bodies)
		if force {
			bodies.Stub = source.StubForForced(bodies)
		} else {
			bodies.Stub = source.StubFor(bodies)
		}
		if bodies.Stub != "" {
			return crossPeerMsg{seq: seq, err: stubError(source.FormatStubHint(bodies.Stub))}
		}
		if policy == "" {
			policy = "trim"
		}
		result, err := diff.Compare(bodies.Before, bodies.After, policy)
		if err != nil {
			return crossPeerMsg{seq: seq, err: err}
		}
		return crossPeerMsg{
			seq: seq, path: info.Path, status: info.Status, rows: result.Rows,
			holdLeft: holdLeft, fromLine: fromLine,
			landLine: land.Line, landSide: land.Side,
		}
	}
}

type stubError string

func (e stubError) Error() string { return "skipped: " + string(e) }

func (model Model) onCrossPeer(msg crossPeerMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.crossSeq {
		return model, nil
	}
	if msg.err != nil {
		if len(model.moveStack) > 0 {
			model.moveStack = model.moveStack[:len(model.moveStack)-1]
		}
		model.status = msg.err.Error()
		return model, nil
	}
	annotateRows(msg.rows, msg.path, model.moves)
	model.crossPeer = &crossPeer{
		path: msg.path, status: msg.status, rows: msg.rows,
		holdLeft: msg.holdLeft, fromLine: msg.fromLine,
		landLine: msg.landLine, landSide: msg.landSide,
	}
	model.focus = focusDiff
	model = model.alignCrossPeer()
	model.status = ""
	return model, nil
}

func (model Model) beginCrossPeer(from moves.Key, target moves.Target) (tea.Model, tea.Cmd) {
	idx := indexOfFile(model.files, source.FileInfo{Path: target.Path})
	if idx < 0 {
		model.moveStack = model.moveStack[:len(model.moveStack)-1]
		model.status = "moved file not in list"
		return model, nil
	}
	model.clearCrossPeer()
	model.crossSeq++
	model.focus = focusDiff
	model.status = "loading counterpart…"
	holdLeft := from.Side == moves.SideRemoved
	cmd := loadCrossPeerCmd(
		model.repo, model.selectedEntry(), model.files[idx],
		model.crossSeq, holdLeft, from.Line, target, false, model.whitespacePolicy(),
	)
	return model, cmd
}
