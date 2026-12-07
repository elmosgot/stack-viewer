package ui

import "github.com/elmosgot/stack-viewer/internal/diff"

func (model Model) diffDisplay() []diff.DisplayRow {
	display := diff.DisplayRows(model.diffRows, model.expandUnchanged)
	switch model.viewMode {
	case viewUnified:
		return diff.ExpandUnified(display)
	case viewInline:
		return diff.ExpandInline(display)
	default:
		return display
	}
}

func (model Model) rowsDisplay(rows []diff.Row) []diff.DisplayRow {
	// Cross-peer stays side-by-side even when unified/inline is on.
	return diff.DisplayRows(rows, model.expandUnchanged)
}
