package diff

// ExpandUnified turns side-by-side display rows into stacked unified lines.
func ExpandUnified(display []DisplayRow) []DisplayRow {
	out := make([]DisplayRow, 0, len(display)*2)
	for _, item := range display {
		if item.Kind == displayKindCollapse {
			out = append(out, item)
			continue
		}
		row := item.Row
		if rowIsUnchanged(row) {
			out = append(out, DisplayRow{
				Kind: displayKindRow, Row: row, Unified: UnifiedContext,
			})
			continue
		}
		if sideHasText(row.Left) {
			out = append(out, DisplayRow{
				Kind: displayKindRow,
				Row: Row{
					Left: row.Left, LeftLine: row.LeftLine,
					MovedLeft: row.MovedLeft, FuzzyLeft: row.FuzzyLeft,
				},
				Unified: UnifiedRemoved,
			})
		}
		if sideHasText(row.Right) {
			out = append(out, DisplayRow{
				Kind: displayKindRow,
				Row: Row{
					Right: row.Right, RightLine: row.RightLine,
					MovedRight: row.MovedRight, FuzzyRight: row.FuzzyRight,
				},
				Unified: UnifiedAdded,
			})
		}
	}
	return out
}
