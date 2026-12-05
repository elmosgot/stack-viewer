package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) diffDisplay() []diff.DisplayRow {
	return diff.DisplayRows(model.diffRows, model.expandUnchanged)
}

func (model Model) rowsDisplay(rows []diff.Row) []diff.DisplayRow {
	return diff.DisplayRows(rows, model.expandUnchanged)
}
