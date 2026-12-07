package diff

import "strings"

// demoteEqualChangeRows turns identical −/+ pairs into unchanged rows so
// insert-above cases are not painted as both deleted and added.
func demoteEqualChangeRows(rows []Row) []Row {
	if len(rows) == 0 {
		return rows
	}
	out := scrubEmptyChangeSegments(rows)
	out = demoteSameRowEquals(out)
	return demoteCrossRunEquals(out)
}

// scrubEmptyChangeSegments drops empty KindAdded spans glued onto an
// otherwise unchanged right side (jbdiff insert-above quirk). Empty
// KindRemoved spans are kept — they can be real blank-line deletions.
func scrubEmptyChangeSegments(rows []Row) []Row {
	out := make([]Row, len(rows))
	for i, row := range rows {
		row.Right = scrubEmptyAddedAmongUnchanged(row.Right)
		out[i] = row
	}
	return out
}

func scrubEmptyAddedAmongUnchanged(segments []Segment) []Segment {
	if len(segments) == 0 {
		return segments
	}
	hasUnchangedText := false
	hasEmptyAdded := false
	for _, segment := range segments {
		if segment.Kind == KindUnchanged && strings.TrimSpace(segment.Text) != "" {
			hasUnchangedText = true
		}
		if segment.Kind == KindAdded && strings.TrimSpace(segment.Text) == "" {
			hasEmptyAdded = true
		}
	}
	if !hasUnchangedText || !hasEmptyAdded {
		return segments
	}
	out := make([]Segment, 0, len(segments))
	for _, segment := range segments {
		if segment.Kind == KindAdded && strings.TrimSpace(segment.Text) == "" {
			continue
		}
		out = append(out, segment)
	}
	return out
}

func demoteSameRowEquals(rows []Row) []Row {
	out := make([]Row, len(rows))
	for i, row := range rows {
		left := joinSegments(row.Left)
		right := joinSegments(row.Right)
		// Only pure −/+ zipped pairs (not mixed unchanged+removed on one side).
		if left != "" && left == right && isPureRemoved(row.Left) && isPureAdded(row.Right) {
			out[i] = unchangedPair(left, row)
			continue
		}
		out[i] = row
	}
	return out
}

func isPureRemoved(segments []Segment) bool {
	if len(segments) == 0 {
		return false
	}
	for _, segment := range segments {
		if segment.Kind != KindRemoved {
			return false
		}
	}
	return true
}

func isPureAdded(segments []Segment) bool {
	if len(segments) == 0 {
		return false
	}
	for _, segment := range segments {
		if segment.Kind != KindAdded {
			return false
		}
	}
	return true
}

func demoteCrossRunEquals(rows []Row) []Row {
	out := make([]Row, 0, len(rows))
	i := 0
	for i < len(rows) {
		if rowIsUnchanged(rows[i]) {
			out = append(out, rows[i])
			i++
			continue
		}
		end := i
		for end < len(rows) && !rowIsUnchanged(rows[end]) {
			end++
		}
		out = append(out, demoteChangeRun(rows[i:end])...)
		i = end
	}
	return out
}

func demoteChangeRun(run []Row) []Row {
	type match struct{ left, right int }
	var leftOnly, rightOnly []int
	for i, row := range run {
		if _, ok := leftOnlyRemoved(row); ok {
			leftOnly = append(leftOnly, i)
		}
		if _, ok := rightOnlyAdded(row); ok {
			rightOnly = append(rightOnly, i)
		}
	}
	matchedLeft := make(map[int]bool)
	matchedRight := make(map[int]bool)
	var matches []match
	rightCursor := 0
	for _, leftIdx := range leftOnly {
		leftText, _ := leftOnlyRemoved(run[leftIdx])
		if leftText == "" {
			continue
		}
		for rightCursor < len(rightOnly) && matchedRight[rightOnly[rightCursor]] {
			rightCursor++
		}
		found := -1
		for j := rightCursor; j < len(rightOnly); j++ {
			rightIdx := rightOnly[j]
			if matchedRight[rightIdx] {
				continue
			}
			rightText, _ := rightOnlyAdded(run[rightIdx])
			if rightText != "" && leftText == rightText {
				found = rightIdx
				rightCursor = j + 1
				break
			}
		}
		if found < 0 {
			continue
		}
		matchedLeft[leftIdx] = true
		matchedRight[found] = true
		matches = append(matches, match{left: leftIdx, right: found})
	}
	if len(matches) == 0 {
		return append([]Row(nil), run...)
	}
	out := make([]Row, 0, len(run))
	for i, row := range run {
		if matchedLeft[i] {
			continue
		}
		if matchedRight[i] {
			text, _ := rightOnlyAdded(row)
			out = append(out, unchangedPair(text, row))
			continue
		}
		out = append(out, row)
	}
	return out
}

func leftOnlyRemoved(row Row) (string, bool) {
	if !hasAnyKind(row.Left, KindRemoved) || joinSegments(row.Left) == "" {
		return "", false
	}
	if hasAnyKind(row.Right, KindAdded) || joinSegments(row.Right) != "" {
		return "", false
	}
	return joinSegments(row.Left), true
}

func rightOnlyAdded(row Row) (string, bool) {
	if !hasAnyKind(row.Right, KindAdded) || joinSegments(row.Right) == "" {
		return "", false
	}
	if hasAnyKind(row.Left, KindRemoved) || joinSegments(row.Left) != "" {
		return "", false
	}
	return joinSegments(row.Right), true
}

func unchangedPair(text string, base Row) Row {
	return Row{
		Left:      []Segment{{Kind: KindUnchanged, Text: text}},
		Right:     []Segment{{Kind: KindUnchanged, Text: text}},
		LeftLine:  base.LeftLine,
		RightLine: base.RightLine,
	}
}

func hasAnyKind(segments []Segment, kind SegmentKind) bool {
	for _, segment := range segments {
		if segment.Kind == kind {
			return true
		}
	}
	return false
}
