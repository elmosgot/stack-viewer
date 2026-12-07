package ui

import "strings"

func keepAncestors(rows []sourceRow) []sourceRow {
	keep := make([]bool, len(rows))
	markMatches(rows, keep)
	markPathHeaderAncestors(rows, keep)
	markSectionAncestors(rows, keep)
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

// markPathHeaderAncestors keeps muted path headers that wrap a kept leaf.
func markPathHeaderAncestors(rows []sourceRow, keep []bool) {
	for i, row := range rows {
		if row.selectable {
			continue
		}
		for j := i + 1; j < len(rows); j++ {
			if rows[j].indent <= row.indent && rows[j].expandable {
				break
			}
			if rows[j].indent <= row.indent && !rows[j].selectable {
				break
			}
			if keep[j] && rows[j].indent > row.indent {
				keep[i] = true
				break
			}
		}
	}
}

// markSectionAncestors keeps top section headers that contain kept rows.
func markSectionAncestors(rows []sourceRow, keep []bool) {
	for i, row := range rows {
		if !isTopSectionKey(row.nodeKey) {
			continue
		}
		for j := i + 1; j < len(rows); j++ {
			if isTopSectionKey(rows[j].nodeKey) {
				break
			}
			if keep[j] {
				keep[i] = true
				break
			}
		}
	}
}

func isTopSectionKey(key string) bool {
	return strings.HasPrefix(key, "group:") && !strings.HasPrefix(key, "group:path:")
}
