package moves

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/moves/lang"
)

func lineShingles(lines []Line, idxs []int, profile lang.Profile) map[string]bool {
	out := map[string]bool{}
	for _, idx := range idxs {
		toks := lang.Tokenize(lines[idx].Text, profile)
		texts := make([]string, len(toks))
		for i, tok := range toks {
			if tok.Kind == lang.KindIdent {
				texts[i] = "¤"
				continue
			}
			texts[i] = tok.Text
		}
		for i := 0; i+3 <= len(texts); i++ {
			out[strings.Join(texts[i:i+3], "\x00")] = true
		}
		if len(texts) > 0 && len(texts) < 3 {
			out[strings.Join(texts, "\x00")] = true
		}
	}
	return out
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}
