package moves

import "github.com/elmosgot/stack-viewer/internal/moves/lang"

func fuzzyPass(
	files []FileSides,
	usedRem, usedAdd map[Key]bool,
	index Index,
) {
	growFromAnchors(files, usedRem, usedAdd, index)
	matchFuzzyCandidates(files, usedRem, usedAdd, index, true)
	matchFuzzyCandidates(files, usedRem, usedAdd, index, false)
}

type fuzzyCand struct {
	ref      runRef
	idxs     []int
	lines    []Line
	shingles map[string]bool
}

func unusedNonTrivial(
	files []FileSides, ref runRef, lines []Line, used map[Key]bool,
) []int {
	out := make([]int, 0)
	for i, line := range lines {
		if IsTrivial(Normalize(line.Text)) {
			continue
		}
		if lineUsed(files, ref, line.Line, used) {
			continue
		}
		out = append(out, i)
	}
	return out
}

func collectFuzzyCands(files []FileSides, used map[Key]bool, added bool) []fuzzyCand {
	out := make([]fuzzyCand, 0)
	for fi, file := range files {
		runs := file.Removed
		side := SideRemoved
		if added {
			runs = file.Added
			side = SideAdded
		}
		profile := lang.ForPath(file.Path)
		for ri, run := range runs {
			ref := runRef{file: fi, run: ri, side: side}
			idxs := unusedNonTrivial(files, ref, run.Lines, used)
			if len(idxs) < fuzzyMinAlign {
				continue
			}
			out = append(out, fuzzyCand{
				ref: ref, idxs: idxs, lines: run.Lines,
				shingles: lineShingles(run.Lines, idxs, profile),
			})
		}
	}
	return out
}

func matchFuzzyCandidates(
	files []FileSides,
	usedRem, usedAdd map[Key]bool,
	index Index,
	crossOnly bool,
) {
	remCands := collectFuzzyCands(files, usedRem, false)
	addCands := collectFuzzyCands(files, usedAdd, true)
	for _, rem := range remCands {
		best, second, add := bestFuzzyPair(files, rem, addCands, usedRem, usedAdd, crossOnly)
		if add == nil || !best.ok {
			continue
		}
		if second.ok && best.avg-second.avg < fuzzyNearDelta {
			continue
		}
		linkFuzzyPairs(files, rem.ref, add.ref, rem.lines, add.lines, best.pairs, usedRem, usedAdd, index)
	}
}

type scoredAlign struct {
	pairs []AlignPair
	avg   float64
	ok    bool
}

func bestFuzzyPair(
	files []FileSides,
	rem fuzzyCand,
	adds []fuzzyCand,
	usedRem, usedAdd map[Key]bool,
	crossOnly bool,
) (best, second scoredAlign, pick *fuzzyCand) {
	remPath := files[rem.ref.file].Path
	profile := lang.ForPath(remPath)
	for i := range adds {
		add := &adds[i]
		addPath := files[add.ref.file].Path
		cross := remPath != addPath
		if crossOnly != cross {
			continue
		}
		if jaccard(rem.shingles, add.shingles) < shingleJaccard {
			continue
		}
		if anyUsedIdx(files, rem.ref, rem.lines, rem.idxs, usedRem) ||
			anyUsedIdx(files, add.ref, add.lines, add.idxs, usedAdd) {
			continue
		}
		pairs := AlignNonTrivial(rem.lines, add.lines, rem.idxs, add.idxs, profile)
		avg, ok := alignmentScore(pairs)
		scored := scoredAlign{pairs: pairs, avg: avg, ok: ok}
		if !ok {
			continue
		}
		if !best.ok || scored.avg > best.avg {
			second = best
			best = scored
			pick = add
			continue
		}
		if !second.ok || scored.avg > second.avg {
			second = scored
		}
	}
	return best, second, pick
}

func anyUsedIdx(
	files []FileSides, ref runRef, lines []Line, idxs []int, used map[Key]bool,
) bool {
	for _, idx := range idxs {
		if lineUsed(files, ref, lines[idx].Line, used) {
			return true
		}
	}
	return false
}
