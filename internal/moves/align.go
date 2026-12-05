package moves

import "github.com/elmosgot/stack-viewer/internal/moves/lang"

// AlignPair links one removed non-trivial line index to one added index.
type AlignPair struct {
	RemIdx int
	AddIdx int
	Sim    float64
}

// AlignNonTrivial aligns non-trivial line indexes of two runs with NW.
func AlignNonTrivial(
	remLines, addLines []Line,
	remIdx, addIdx []int,
	profile lang.Profile,
) []AlignPair {
	if len(remIdx) == 0 || len(addIdx) == 0 {
		return nil
	}
	n, m := len(remIdx), len(addIdx)
	toksA := make([][]lang.Token, n)
	toksB := make([][]lang.Token, m)
	for i, idx := range remIdx {
		toksA[i] = lang.Tokenize(remLines[idx].Text, profile)
	}
	for j, idx := range addIdx {
		toksB[j] = lang.Tokenize(addLines[idx].Text, profile)
	}
	sim := make([][]float64, n)
	for i := range sim {
		sim[i] = make([]float64, m)
		for j := range sim[i] {
			sim[i][j] = LineSimilarity(toksA[i], toksB[j])
		}
	}
	return tracebackAlign(sim, remIdx, addIdx)
}

func tracebackAlign(sim [][]float64, remIdx, addIdx []int) []AlignPair {
	n, m := len(remIdx), len(addIdx)
	dp := make([][]float64, n+1)
	bt := make([][]byte, n+1) // 0 diag, 1 up, 2 left
	for i := range dp {
		dp[i] = make([]float64, m+1)
		bt[i] = make([]byte, m+1)
	}
	for i := 1; i <= n; i++ {
		dp[i][0] = float64(i) * gapPenalty
		bt[i][0] = 1
	}
	for j := 1; j <= m; j++ {
		dp[0][j] = float64(j) * gapPenalty
		bt[0][j] = 2
	}
	fillAlignDP(dp, bt, sim)
	return walkAlign(bt, sim, remIdx, addIdx)
}

func fillAlignDP(dp [][]float64, bt [][]byte, sim [][]float64) {
	n := len(sim)
	m := len(sim[0])
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			s := sim[i-1][j-1]
			diag := dp[i-1][j-1]
			if s >= lineSimMin {
				diag += s
			} else {
				diag += gapPenalty
			}
			up := dp[i-1][j] + gapPenalty
			left := dp[i][j-1] + gapPenalty
			dp[i][j], bt[i][j] = bestAlign(diag, up, left)
		}
	}
}

func bestAlign(diag, up, left float64) (float64, byte) {
	best, dir := diag, byte(0)
	if up > best {
		best, dir = up, 1
	}
	if left > best {
		best, dir = left, 2
	}
	return best, dir
}

func walkAlign(bt [][]byte, sim [][]float64, remIdx, addIdx []int) []AlignPair {
	i, j := len(remIdx), len(addIdx)
	var pairs []AlignPair
	for i > 0 || j > 0 {
		if i > 0 && j > 0 && bt[i][j] == 0 {
			if sim[i-1][j-1] >= lineSimMin {
				pairs = append(pairs, AlignPair{
					RemIdx: remIdx[i-1], AddIdx: addIdx[j-1], Sim: sim[i-1][j-1],
				})
			}
			i--
			j--
			continue
		}
		if i > 0 && (j == 0 || bt[i][j] == 1) {
			i--
			continue
		}
		j--
	}
	for left, right := 0, len(pairs)-1; left < right; left, right = left+1, right-1 {
		pairs[left], pairs[right] = pairs[right], pairs[left]
	}
	return pairs
}

func alignmentScore(pairs []AlignPair) (avg float64, ok bool) {
	if len(pairs) < fuzzyMinAlign {
		return 0, false
	}
	sum := 0.0
	for _, p := range pairs {
		sum += p.Sim
	}
	avg = sum / float64(len(pairs))
	return avg, avg >= blockSimMin
}
