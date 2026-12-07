package diff

const (
	unchangedContext           = 3
	unchangedCollapseThreshold = unchangedContext * 2
	displayKindRow             = "row"
	displayKindCollapse        = "collapse"
)

// UnifiedKind tags a display row expanded for unified painting.
type UnifiedKind int

const (
	UnifiedNone UnifiedKind = iota
	UnifiedContext
	UnifiedRemoved
	UnifiedAdded
	// UnifiedInline is a single replace line: shared text once with − and + spans.
	UnifiedInline
)

// DisplayRow is a visible diff line after collapse.
type DisplayRow struct {
	Kind        string // "row" or "collapse"
	Row         Row
	HiddenCount int
	Unified     UnifiedKind
}

func rowIsUnchanged(row Row) bool {
	for _, segment := range row.Left {
		if segment.Kind == KindRemoved {
			return false
		}
	}
	for _, segment := range row.Right {
		if segment.Kind == KindAdded {
			return false
		}
	}
	return sideHasText(row.Left) || sideHasText(row.Right)
}

func sideHasText(segments []Segment) bool {
	for _, segment := range segments {
		if segment.Text != "" {
			return true
		}
	}
	return len(segments) > 0
}

// DisplayRows returns visible diff lines, optionally expanding all unchanged context.
func DisplayRows(rows []Row, expand bool) []DisplayRow {
	if expand {
		out := make([]DisplayRow, 0, len(rows))
		for _, row := range rows {
			out = append(out, DisplayRow{Kind: displayKindRow, Row: row})
		}
		return out
	}
	return CollapseUnchanged(rows)
}

// CollapseUnchanged hides long unchanged runs (Zooid Changes default).
func CollapseUnchanged(rows []Row) []DisplayRow {
	out := make([]DisplayRow, 0, len(rows))
	index := 0
	for index < len(rows) {
		if !rowIsUnchanged(rows[index]) {
			out = append(out, DisplayRow{Kind: displayKindRow, Row: rows[index]})
			index++
			continue
		}
		end := index
		for end < len(rows) && rowIsUnchanged(rows[end]) {
			end++
		}
		out = append(out, collapseRun(rows[index:end])...)
		index = end
	}
	return out
}

func collapseRun(run []Row) []DisplayRow {
	if len(run) <= unchangedCollapseThreshold {
		out := make([]DisplayRow, 0, len(run))
		for _, row := range run {
			out = append(out, DisplayRow{Kind: displayKindRow, Row: row})
		}
		return out
	}
	hidden := len(run) - unchangedCollapseThreshold
	out := make([]DisplayRow, 0, unchangedCollapseThreshold+1)
	for i := 0; i < unchangedContext; i++ {
		out = append(out, DisplayRow{Kind: displayKindRow, Row: run[i]})
	}
	out = append(out, DisplayRow{Kind: displayKindCollapse, HiddenCount: hidden})
	for i := len(run) - unchangedContext; i < len(run); i++ {
		out = append(out, DisplayRow{Kind: displayKindRow, Row: run[i]})
	}
	return out
}
