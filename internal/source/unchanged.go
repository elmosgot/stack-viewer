package source

import "strings"

// filterTextChanges drops paths whose prepared before/after text has no
// meaningful change (byte-identical, or blank-line / trailing-whitespace only).
// Load errors keep the path so failures stay visible.
func filterTextChanges(repo string, entry Entry, files []FileInfo) ([]FileInfo, error) {
	if len(files) == 0 {
		return files, nil
	}
	out := make([]FileInfo, 0, len(files))
	for _, info := range files {
		bodies, err := LoadBodies(repo, entry, info)
		if err != nil {
			out = append(out, info)
			continue
		}
		bodies = PrepareBodies(bodies)
		if !hasMeaningfulTextChange(bodies.Before, bodies.After) {
			continue
		}
		out = append(out, info)
	}
	return out, nil
}

func hasMeaningfulTextChange(before, after string) bool {
	if before == after {
		return false
	}
	return significantText(before) != significantText(after)
}

// significantText normalizes the way jbdiff "trim" tends to hide noise:
// CRLF → LF, strip trailing spaces per line, drop blank lines.
func significantText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return strings.Join(out, "\n")
}
