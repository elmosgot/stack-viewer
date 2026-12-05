package moves

func applyMergeRegion(
	files []FileSides,
	index Index,
	remRef, addRef runRef,
	pairs []mergePair,
) {
	remPath := files[remRef.file].Path
	addPath := files[addRef.file].Path
	for _, pair := range pairs {
		index.markFuzzy(Key{Path: remPath, Side: SideRemoved, Line: pair.remLine})
	}
	remLo, remHi := pairs[0].remIdx, pairs[len(pairs)-1].remIdx
	addLo, addHi := minPairIdx(pairs, true), maxPairIdx(pairs, true)
	remRun := files[remRef.file].Removed[remRef.run]
	addRun := files[addRef.file].Added[addRef.run]
	fillSide(index, remPath, SideRemoved, remRun.Lines, remLo, remHi, pairs, true, addPath)
	fillSide(index, addPath, SideAdded, addRun.Lines, addLo, addHi, pairs, false, remPath)
}

func minPairIdx(pairs []mergePair, add bool) int {
	best := pairs[0].addIdx
	if !add {
		best = pairs[0].remIdx
	}
	for _, pair := range pairs[1:] {
		v := pair.addIdx
		if !add {
			v = pair.remIdx
		}
		if v < best {
			best = v
		}
	}
	return best
}

func maxPairIdx(pairs []mergePair, add bool) int {
	best := pairs[0].addIdx
	if !add {
		best = pairs[0].remIdx
	}
	for _, pair := range pairs[1:] {
		v := pair.addIdx
		if !add {
			v = pair.remIdx
		}
		if v > best {
			best = v
		}
	}
	return best
}

func fillSide(
	index Index,
	path string,
	side Side,
	lines []Line,
	lo, hi int,
	pairs []mergePair,
	fromRem bool,
	peerPath string,
) {
	for i := lo; i <= hi && i < len(lines); i++ {
		from := Key{Path: path, Side: side, Line: lines[i].Line}
		if _, ok := index.Links[from]; ok {
			continue
		}
		to := nearestPeer(i, pairs, fromRem, peerPath)
		index.linkOneWay(from, to)
	}
}

func nearestPeer(idx int, pairs []mergePair, fromRem bool, peerPath string) Target {
	best := pairs[0]
	bestDist := absInt(idx - pairIdx(best, fromRem))
	for _, pair := range pairs[1:] {
		d := absInt(idx - pairIdx(pair, fromRem))
		if d < bestDist || (d == bestDist && pairIdx(pair, fromRem) < pairIdx(best, fromRem)) {
			best = pair
			bestDist = d
		}
	}
	if fromRem {
		return Target{Path: peerPath, Side: SideAdded, Line: best.addLine, Fuzzy: true}
	}
	return Target{Path: peerPath, Side: SideRemoved, Line: best.remLine, Fuzzy: true}
}

func pairIdx(pair mergePair, fromRem bool) int {
	if fromRem {
		return pair.remIdx
	}
	return pair.addIdx
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
