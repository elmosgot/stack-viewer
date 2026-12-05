package moves

import (
	"strings"
	"unicode"
)

// Normalize strips all whitespace from text for comparison.
func Normalize(text string) string {
	var out strings.Builder
	out.Grow(len(text))
	for _, r := range text {
		if !unicode.IsSpace(r) {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// IsTrivial reports whether a normalized line is too weak to seed a match.
// Empty, punctuation-only, or short letter/digit tokens (< 3) are trivial.
func IsTrivial(normalized string) bool {
	if normalized == "" {
		return true
	}
	letters := 0
	for _, r := range normalized {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters++
		}
	}
	return letters < 3
}
