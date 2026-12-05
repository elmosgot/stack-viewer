package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) diffDisplay() []diff.DisplayRow {
	display := diff.DisplayRows(model.diffRows, model.expandUnchanged)
	if model.unified {
		return diff.ExpandUnified(display)
	}
	return display
}

func (model Model) rowsDisplay(rows []diff.Row) []diff.DisplayRow {
	// Cross-peer stays side-by-side even when unified is on.
	return diff.DisplayRows(rows, model.expandUnchanged)
}
