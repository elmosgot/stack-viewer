package diff

// ExpandUnified turns side-by-side display rows into stacked unified lines.
// Contiguous change runs emit all removed halves, then all added halves
// (classic −−−+++ hunk order). Word-level replaces stay stacked −/+.
func ExpandUnified(display []DisplayRow) []DisplayRow {
	return expandUnifiedMode(display, false)
}

// ExpandInline is like ExpandUnified, but word-level replaces become one
// UnifiedInline line (shared text once with adjacent −/+ spans).
func ExpandInline(display []DisplayRow) []DisplayRow {
	return expandUnifiedMode(display, true)
}

func expandUnifiedMode(display []DisplayRow, inline bool) []DisplayRow {
	out := make([]DisplayRow, 0, len(display)*2)
	for i := 0; i < len(display); {
		item := display[i]
		if item.Kind == displayKindCollapse {
			out = append(out, item)
			i++
			continue
		}
		if rowIsUnchanged(item.Row) {
			out = append(out, DisplayRow{
				Kind: displayKindRow, Row: item.Row, Unified: UnifiedContext,
			})
			i++
			continue
		}
		kind := unifiedChangeRunKind(item.Row)
		start := i
		i++
		for i < len(display) {
			next := display[i]
			if next.Kind == displayKindCollapse || rowIsUnchanged(next.Row) {
				break
			}
			if unifiedChangeRunKind(next.Row) != kind {
				break
			}
			i++
		}
		out = append(out, groupUnifiedChangeRun(display[start:i], inline)...)
	}
	return out
}

func unifiedChangeRunKind(row Row) int {
	if row.MovedLeft || row.MovedRight {
		return blockKindMoved
	}
	return blockKindChange
}

func groupUnifiedChangeRun(items []DisplayRow, inline bool) []DisplayRow {
	out := make([]DisplayRow, 0, len(items)*2)
	var removes, adds []DisplayRow
	flushOneSided := func() {
		out = append(out, removes...)
		out = append(out, adds...)
		removes = nil
		adds = nil
	}
	for _, item := range items {
		row := item.Row
		hasRem := hasAnyKind(row.Left, KindRemoved)
		hasAdd := hasAnyKind(row.Right, KindAdded)
		if inline && rowIsInlineReplace(row) {
			flushOneSided()
			out = append(out, DisplayRow{
				Kind:    displayKindRow,
				Row:     row,
				Unified: UnifiedInline,
			})
			continue
		}
		if hasRem {
			removes = append(removes, DisplayRow{
				Kind: displayKindRow,
				Row: Row{
					Left: row.Left, LeftLine: row.LeftLine,
					MovedLeft: row.MovedLeft, FuzzyLeft: row.FuzzyLeft,
				},
				Unified: UnifiedRemoved,
			})
		}
		if hasAdd {
			adds = append(adds, DisplayRow{
				Kind: displayKindRow,
				Row: Row{
					Right: row.Right, RightLine: row.RightLine,
					MovedRight: row.MovedRight, FuzzyRight: row.FuzzyRight,
				},
				Unified: UnifiedAdded,
			})
		}
	}
	flushOneSided()
	return out
}

// rowIsInlineReplace is a word-level replace (shared context on the line).
// Whole-line replaces stay stacked −/+ so chroma paint (0002) still applies.
func rowIsInlineReplace(row Row) bool {
	if !hasAnyKind(row.Left, KindRemoved) || !hasAnyKind(row.Right, KindAdded) {
		return false
	}
	if isWholeLineChange(row.Left, KindRemoved) && isWholeLineChange(row.Right, KindAdded) {
		return false
	}
	return true
}

// mergeInlineSegments joins left/right word-diff sides into one stream:
// unchanged text once, with removed spans immediately followed by added spans.
func mergeInlineSegments(left, right []Segment) []Segment {
	out := make([]Segment, 0, len(left)+len(right))
	leftIdx, rightIdx := 0, 0
	for leftIdx < len(left) || rightIdx < len(right) {
		for leftIdx < len(left) && left[leftIdx].Kind == KindRemoved {
			out = append(out, left[leftIdx])
			leftIdx++
		}
		for rightIdx < len(right) && right[rightIdx].Kind == KindAdded {
			out = append(out, right[rightIdx])
			rightIdx++
		}
		if leftIdx < len(left) && left[leftIdx].Kind == KindUnchanged {
			out = append(out, left[leftIdx])
			if rightIdx < len(right) && right[rightIdx].Kind == KindUnchanged &&
				right[rightIdx].Text == left[leftIdx].Text {
				rightIdx++
			}
			leftIdx++
			continue
		}
		if rightIdx < len(right) && right[rightIdx].Kind == KindUnchanged {
			out = append(out, right[rightIdx])
			rightIdx++
			continue
		}
		if leftIdx < len(left) {
			out = append(out, left[leftIdx])
			leftIdx++
			continue
		}
		if rightIdx < len(right) {
			out = append(out, right[rightIdx])
			rightIdx++
		}
	}
	return out
}
