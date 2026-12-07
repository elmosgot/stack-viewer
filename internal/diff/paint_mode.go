package diff

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type paintMode int

const (
	paintModeDiff paintMode = iota
	paintModeAddedFile
	paintModeDeletedFile
)

func paintModesForStatus(status source.Status) (left, right paintMode) {
	switch status {
	case source.StatusAdd, source.StatusUntracked:
		return paintModeDiff, paintModeAddedFile
	case source.StatusDelete:
		return paintModeDeletedFile, paintModeDiff
	default:
		return paintModeDiff, paintModeDiff
	}
}

func singleColumn(status source.Status) bool {
	return source.IsNewFile(status) || status == source.StatusDelete
}

func sideMode(segments []Segment, kind SegmentKind, whole, fallback paintMode) paintMode {
	if fallback == paintModeDiff && isWholeLineChange(segments, kind) {
		return whole
	}
	return fallback
}

// WholeLineRemoved reports whether the left side is a full-line removal.
func WholeLineRemoved(segments []Segment) bool {
	return isWholeLineChange(segments, KindRemoved)
}

// WholeLineAdded reports whether the right side is a full-line addition.
func WholeLineAdded(segments []Segment) bool {
	return isWholeLineChange(segments, KindAdded)
}

func isWholeLineChange(segments []Segment, kind SegmentKind) bool {
	hasChange := false
	for _, segment := range segments {
		if segment.Kind == kind {
			hasChange = true
			continue
		}
		if strings.TrimSpace(segment.Text) != "" {
			return false
		}
	}
	return hasChange
}
