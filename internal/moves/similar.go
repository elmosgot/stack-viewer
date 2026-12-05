package moves

import "github.com/elmosgot/stack-viewer/internal/moves/lang"

const (
	lineSimMin     = 0.6
	blockSimMin    = 0.7
	identPartial   = 0.5
	fuzzyMinAlign  = 4
	fuzzyNearDelta = 0.05
	shingleJaccard = 0.3
	fuzzyWindow    = 40
	gapPenalty     = -0.4
)

// LineSimilarity scores two token sequences in [0,1].
// Matching keywords/literals/numbers/punct need equal text.
// Differing identifiers contribute identPartial of a match.
func LineSimilarity(a, b []lang.Token) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	maxLen := len(a)
	if len(b) > maxLen {
		maxLen = len(b)
	}
	if maxLen == 0 {
		return 1
	}
	return tokenLCS(a, b) / float64(maxLen)
}

func tokenLCS(a, b []lang.Token) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	prev := make([]float64, len(b)+1)
	cur := make([]float64, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			score := tokenMatch(a[i-1], b[j-1])
			diag := prev[j-1] + score
			skipA := prev[j]
			skipB := cur[j-1]
			cur[j] = diag
			if skipA > cur[j] {
				cur[j] = skipA
			}
			if skipB > cur[j] {
				cur[j] = skipB
			}
		}
		prev, cur = cur, prev
		for j := range cur {
			cur[j] = 0
		}
	}
	return prev[len(b)]
}

func tokenMatch(a, b lang.Token) float64 {
	if a.Kind == lang.KindIdent && b.Kind == lang.KindIdent {
		if a.Text == b.Text {
			return 1
		}
		return identPartial
	}
	if a.Kind == b.Kind && a.Text == b.Text {
		return 1
	}
	return 0
}
