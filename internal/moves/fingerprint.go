package moves

import (
	"strings"
	"unicode"
)

const identPlaceholder = '¤'

// Fingerprint strips whitespace, keeps quoted string literals, and replaces
// identifiers ($Name / Name) with a placeholder so light renames still match.
func Fingerprint(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	runes := []rune(text)
	for i := 0; i < len(runes); {
		r := runes[i]
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if r == '\'' || r == '"' {
			lit, next := scanQuoted(runes, i)
			out.WriteString(lit)
			i = next
			continue
		}
		if isIdentStart(r) {
			i = skipIdent(runes, i)
			out.WriteRune(identPlaceholder)
			continue
		}
		out.WriteRune(r)
		i++
	}
	return out.String()
}

func scanQuoted(runes []rune, start int) (string, int) {
	quote := runes[start]
	var lit strings.Builder
	lit.WriteRune(quote)
	i := start + 1
	for i < len(runes) {
		r := runes[i]
		lit.WriteRune(r)
		i++
		if r == '\\' && i < len(runes) {
			lit.WriteRune(runes[i])
			i++
			continue
		}
		if r == quote {
			break
		}
	}
	return lit.String(), i
}

func isIdentStart(r rune) bool {
	return r == '$' || unicode.IsLetter(r) || r == '_'
}

func isIdentCont(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func skipIdent(runes []rune, start int) int {
	i := start
	if runes[i] == '$' {
		i++
	}
	for i < len(runes) && isIdentCont(runes[i]) {
		i++
	}
	if i == start {
		return start + 1
	}
	return i
}
