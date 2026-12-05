package lang

func stripComments(line string, p Profile) string {
	runes := []rune(line)
	for _, block := range p.BlockComments {
		start := indexOutsideQuotes(runes, []rune(block.Start), p.Quotes)
		if start < 0 {
			continue
		}
		rest := runes[start+len([]rune(block.Start)):]
		endRel := indexRunes(rest, []rune(block.End))
		if endRel < 0 {
			runes = runes[:start]
			continue
		}
		end := start + len([]rune(block.Start)) + endRel + len([]rune(block.End))
		runes = append(runes[:start], runes[end:]...)
	}
	for _, marker := range p.LineComments {
		idx := indexOutsideQuotes(runes, []rune(marker), p.Quotes)
		if idx >= 0 {
			runes = runes[:idx]
		}
	}
	return string(runes)
}

func indexOutsideQuotes(runes, needle []rune, quotes []rune) int {
	if len(needle) == 0 {
		return -1
	}
	inQuote := rune(0)
	escaped := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if escaped {
			escaped = false
			continue
		}
		if inQuote != 0 {
			if r == '\\' {
				escaped = true
				continue
			}
			if r == inQuote {
				inQuote = 0
			}
			continue
		}
		if isQuote(r, quotes) {
			inQuote = r
			continue
		}
		if hasPrefixAt(runes, i, needle) {
			return i
		}
	}
	return -1
}
