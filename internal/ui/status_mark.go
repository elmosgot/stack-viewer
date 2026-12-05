package ui

import "github.com/elmosgot/stack-viewer/internal/source"

func statusMark(status source.Status) string {
	switch status {
	case source.StatusAdd:
		return "A"
	case source.StatusDelete:
		return "D"
	default:
		return "M"
	}
}
