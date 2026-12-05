package moves

import "strings"

const (
	seedSize           = 3
	minMatchNonTrivial = 4
)

type runRef struct {
	file int
	run  int
	side Side
}

type seedHit struct {
	ref   runRef
	start int
}

// Build pairs removed and added whole-line runs across the change set.
// Cross-file matches are claimed before same-file matches.
func Build(files []FileSides) Index {
	index := newIndex()
	usedRem := map[Key]bool{}
	usedAdd := map[Key]bool{}
	seeds := uniqueSeedHits(buildSeeds(files))
	addedCounts := countSideSeeds(files, true)
	matchPass(files, seeds, addedCounts, usedRem, usedAdd, index, true)
	matchPass(files, seeds, addedCounts, usedRem, usedAdd, index, false)
	fuzzyPass(files, usedRem, usedAdd, index)
	mergeFuzzyRegions(files, index)
	return index
}

func matchPass(
	files []FileSides,
	seeds map[string][]seedHit,
	addedCounts map[string]int,
	usedRem, usedAdd map[Key]bool,
	index Index,
	crossOnly bool,
) {
	for fi, file := range files {
		for ri, run := range file.Added {
			matchAddedRun(
				files, runRef{file: fi, run: ri, side: SideAdded}, run,
				seeds, addedCounts, usedRem, usedAdd, index, crossOnly,
			)
		}
	}
}

func buildSeeds(files []FileSides) map[string][]seedHit {
	seeds := make(map[string][]seedHit)
	for fi, file := range files {
		for ri, run := range file.Removed {
			ref := runRef{file: fi, run: ri, side: SideRemoved}
			nonTriv := nonTrivialIndexes(run.Lines)
			for i := 0; i+seedSize <= len(nonTriv); i++ {
				hash := seedHash(run.Lines, nonTriv[i:i+seedSize])
				seeds[hash] = append(seeds[hash], seedHit{ref: ref, start: nonTriv[i]})
			}
		}
	}
	return seeds
}

func nonTrivialIndexes(lines []Line) []int {
	out := make([]int, 0, len(lines))
	for i, line := range lines {
		if !IsTrivial(Normalize(line.Text)) {
			out = append(out, i)
		}
	}
	return out
}

func seedHash(lines []Line, idxs []int) string {
	parts := make([]string, len(idxs))
	for i, idx := range idxs {
		parts[i] = Fingerprint(lines[idx].Text)
	}
	return strings.Join(parts, "\x00")
}

func countNonTrivial(lines []Line) int {
	n := 0
	for _, line := range lines {
		if !IsTrivial(Normalize(line.Text)) {
			n++
		}
	}
	return n
}

func linkRange(
	files []FileSides,
	remRef runRef, remLines []Line,
	addRef runRef, addLines []Line,
	usedRem, usedAdd map[Key]bool,
	index Index,
) {
	n := len(remLines)
	if len(addLines) < n {
		n = len(addLines)
	}
	remPath := files[remRef.file].Path
	addPath := files[addRef.file].Path
	for i := 0; i < n; i++ {
		from := Key{Path: remPath, Side: SideRemoved, Line: remLines[i].Line}
		to := Key{Path: addPath, Side: SideAdded, Line: addLines[i].Line}
		usedRem[from] = true
		usedAdd[to] = true
		index.link(from, to)
	}
}

func lineUsed(files []FileSides, ref runRef, line int, used map[Key]bool) bool {
	return used[Key{Path: files[ref.file].Path, Side: ref.side, Line: line}]
}

func anyUsed(files []FileSides, ref runRef, lines []Line, used map[Key]bool) bool {
	for _, line := range lines {
		if lineUsed(files, ref, line.Line, used) {
			return true
		}
	}
	return false
}
