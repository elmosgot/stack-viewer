package lang

import (
	"strings"
	"unicode"
)

func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 {
		return 0
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		if hasPrefixAt(hay, i, needle) {
			return i
		}
	}
	return -1
}

func hasPrefixAt(runes []rune, i int, prefix []rune) bool {
	if i+len(prefix) > len(runes) {
		return false
	}
	for j, r := range prefix {
		if runes[i+j] != r {
			return false
		}
	}
	return true
}

func isQuote(r rune, quotes []rune) bool {
	for _, q := range quotes {
		if r == q {
			return true
		}
	}
	return false
}

func scanQuoted(runes []rune, start int) (string, int) {
	quote := runes[start]
	var b strings.Builder
	b.WriteRune(quote)
	i := start + 1
	for i < len(runes) {
		r := runes[i]
		b.WriteRune(r)
		i++
		if r == '\\' && i < len(runes) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		if r == quote {
			break
		}
	}
	return b.String(), i
}

func scanWhile(runes []rune, start int, ok func(rune) bool) (string, int) {
	i := start
	for i < len(runes) && ok(runes[i]) {
		i++
	}
	return string(runes[start:i]), i
}

func isIdentStart(r rune) bool {
	return r == '$' || r == '_' || unicode.IsLetter(r)
}

func isIdentCont(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func scanIdent(runes []rune, start int) (string, int) {
	i := start
	if runes[i] == '$' {
		i++
	}
	for i < len(runes) && isIdentCont(runes[i]) {
		i++
	}
	if i == start {
		return "", start
	}
	if i == start+1 && runes[start] == '$' {
		return "", start
	}
	return string(runes[start:i]), i
}

func isNumberCont(r rune) bool {
	return unicode.IsDigit(r) || r == '.' || r == '_' || r == 'x' || r == 'X' ||
		(r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}
