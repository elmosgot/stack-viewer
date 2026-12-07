package ui

func keepAncestors(rows []sourceRow) []sourceRow {
	keep := make([]bool, len(rows))
	markMatches(rows, keep)
	markHeaderAncestors(rows, keep)
	out := make([]sourceRow, 0, len(rows))
	for i, row := range rows {
		if keep[i] {
			out = append(out, row)
		}
	}
	return out
}

func markMatches(rows []sourceRow, keep []bool) {
	for i, row := range rows {
		if !row.selectable || (row.entry.Label == "" && row.label == "") {
			continue
		}
		if row.entry.Kind == "" && !row.expandable {
			continue
		}
		keep[i] = true
		indent := row.indent
		for j := i - 1; j >= 0 && indent > 0; j-- {
			if rows[j].indent < indent {
				keep[j] = true
				indent = rows[j].indent
			}
		}
	}
}

func markHeaderAncestors(rows []sourceRow, keep []bool) {
	for i, row := range rows {
		if row.selectable {
			continue
		}
		for j := i + 1; j < len(rows); j++ {
			if rows[j].indent == 0 {
				break
			}
			if keep[j] && rows[j].indent > row.indent {
				keep[i] = true
				break
			}
		}
	}
}
