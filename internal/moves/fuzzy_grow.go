package moves

import "github.com/elmosgot/stack-viewer/internal/moves/lang"

type anchorSpan struct {
	remRef runRef
	addRef runRef
	remLo  int
	remHi  int
	addLo  int
	addHi  int
}

func growFromAnchors(
	files []FileSides,
	usedRem, usedAdd map[Key]bool,
	index Index,
) {
	for _, span := range collectAnchors(files, index) {
		growAnchorSide(files, span, usedRem, usedAdd, index, true)
		growAnchorSide(files, span, usedRem, usedAdd, index, false)
	}
}

func collectAnchors(files []FileSides, index Index) []anchorSpan {
	type pairKey struct {
		remFile, remRun, addFile, addRun int
	}
	spans := map[pairKey]*anchorSpan{}
	for from, to := range index.Links {
		if from.Side != SideRemoved {
			continue
		}
		remRef, remIdx, ok := findLineRef(files, from)
		if !ok {
			continue
		}
		addKey := Key{Path: to.Path, Side: to.Side, Line: to.Line}
		addRef, addIdx, ok := findLineRef(files, addKey)
		if !ok {
			continue
		}
		key := pairKey{remRef.file, remRef.run, addRef.file, addRef.run}
		span := spans[key]
		if span == nil {
			span = &anchorSpan{
				remRef: remRef, addRef: addRef,
				remLo: remIdx, remHi: remIdx, addLo: addIdx, addHi: addIdx,
			}
			spans[key] = span
			continue
		}
		if remIdx < span.remLo {
			span.remLo = remIdx
		}
		if remIdx > span.remHi {
			span.remHi = remIdx
		}
		if addIdx < span.addLo {
			span.addLo = addIdx
		}
		if addIdx > span.addHi {
			span.addHi = addIdx
		}
	}
	out := make([]anchorSpan, 0, len(spans))
	for _, span := range spans {
		out = append(out, *span)
	}
	return out
}

func findLineRef(files []FileSides, key Key) (runRef, int, bool) {
	for fi, file := range files {
		if file.Path != key.Path {
			continue
		}
		runs := file.Removed
		if key.Side == SideAdded {
			runs = file.Added
		}
		for ri, run := range runs {
			for i, line := range run.Lines {
				if line.Line == key.Line {
					return runRef{file: fi, run: ri, side: key.Side}, i, true
				}
			}
		}
	}
	return runRef{}, 0, false
}

func growAnchorSide(
	files []FileSides,
	span anchorSpan,
	usedRem, usedAdd map[Key]bool,
	index Index,
	before bool,
) {
	remRun := files[span.remRef.file].Removed[span.remRef.run]
	addRun := files[span.addRef.file].Added[span.addRef.run]
	remIdx := windowIdxs(remRun.Lines, span.remLo, span.remHi, before, files, span.remRef, usedRem)
	addIdx := windowIdxs(addRun.Lines, span.addLo, span.addHi, before, files, span.addRef, usedAdd)
	if len(remIdx) < 1 || len(addIdx) < 1 {
		return
	}
	profile := lang.ForPath(files[span.remRef.file].Path)
	pairs := AlignNonTrivial(remRun.Lines, addRun.Lines, remIdx, addIdx, profile)
	pairs = contiguousNearAnchor(pairs, before, span)
	avg, ok := alignmentScore(pairs)
	if !ok {
		_ = avg
		return
	}
	linkFuzzyPairs(files, span.remRef, span.addRef, remRun.Lines, addRun.Lines, pairs, usedRem, usedAdd, index)
}

func windowIdxs(
	lines []Line, lo, hi int, before bool,
	files []FileSides, ref runRef, used map[Key]bool,
) []int {
	start, end := hi+1, len(lines)
	if before {
		start, end = 0, lo
	}
	if end-start > fuzzyWindow {
		if before {
			start = end - fuzzyWindow
		} else {
			end = start + fuzzyWindow
		}
	}
	out := make([]int, 0)
	for i := start; i < end; i++ {
		if IsTrivial(Normalize(lines[i].Text)) {
			continue
		}
		if lineUsed(files, ref, lines[i].Line, used) {
			continue
		}
		out = append(out, i)
	}
	return out
}

func contiguousNearAnchor(pairs []AlignPair, _ bool, _ anchorSpan) []AlignPair {
	return pairs
}
