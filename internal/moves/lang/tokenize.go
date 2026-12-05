package lang

import "unicode"

// Kind classifies a token for similarity scoring.
type Kind int

const (
	KindIdent Kind = iota
	KindKeyword
	KindNumber
	KindLiteral
	KindPunct
)

// Token is one lexeme from a source line.
type Token struct {
	Kind Kind
	Text string
}

// Tokenize splits a line into tokens using the profile's comment and quote rules.
func Tokenize(line string, p Profile) []Token {
	code := stripComments(line, p)
	runes := []rune(code)
	out := make([]Token, 0, 8)
	for i := 0; i < len(runes); {
		r := runes[i]
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if isQuote(r, p.Quotes) {
			lit, next := scanQuoted(runes, i)
			out = append(out, Token{Kind: KindLiteral, Text: lit})
			i = next
			continue
		}
		if unicode.IsDigit(r) {
			num, next := scanWhile(runes, i, isNumberCont)
			out = append(out, Token{Kind: KindNumber, Text: num})
			i = next
			continue
		}
		if isIdentStart(r) {
			ident, next := scanIdent(runes, i)
			if next == i {
				out = append(out, Token{Kind: KindPunct, Text: string(r)})
				i++
				continue
			}
			kind := KindIdent
			if p.Keywords[ident] {
				kind = KindKeyword
			}
			out = append(out, Token{Kind: kind, Text: ident})
			i = next
			continue
		}
		out = append(out, Token{Kind: KindPunct, Text: string(r)})
		i++
	}
	return out
}
