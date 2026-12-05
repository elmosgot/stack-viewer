package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/elmosgot/stack-viewer/internal/moves"
)

func (model Model) onMovesProgress(msg movesProgressMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.movesSeq {
		return model, nil
	}
	model.movesState = fmt.Sprintf("indexing moves %d/%d", msg.done, msg.total)
	return model, stepMoves(msg.work)
}

func (model Model) onMoves(msg movesMsg) (tea.Model, tea.Cmd) {
	if msg.seq != model.movesSeq {
		return model, nil
	}
	model.movesState = ""
	if msg.skip != "" {
		model.moves = moves.Index{}
		model.status = msg.skip
		return model, nil
	}
	if msg.err != nil {
		model.moves = moves.Index{}
		model.status = msg.err.Error()
		return model, nil
	}
	model.moves = msg.index
	model.annotateMoves()
	model.clampChangeBlockIdx()
	return model, nil
}
