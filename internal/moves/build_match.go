package moves

func matchAddedRun(
	files []FileSides,
	addRef runRef,
	addRun Run,
	seeds map[string][]seedHit,
	addedCounts map[string]int,
	usedRem, usedAdd map[Key]bool,
	index Index,
	crossOnly bool,
) {
	nonTriv := nonTrivialIndexes(addRun.Lines)
	for i := 0; i+seedSize <= len(nonTriv); i++ {
		if lineUsed(files, addRef, addRun.Lines[nonTriv[i]].Line, usedAdd) {
			continue
		}
		addSeed := nonTriv[i : i+seedSize]
		hash := seedHash(addRun.Lines, addSeed)
		if addedCounts[hash] != 1 {
			continue
		}
		hit := pickSeed(files, addRef, seeds[hash], usedRem, crossOnly)
		if hit == nil {
			continue
		}
		remRun := files[hit.ref.file].Removed[hit.ref.run]
		remSeed := seedWindowAt(nonTrivialIndexes(remRun.Lines), hit.start)
		if remSeed == nil || !spansEqual(remRun.Lines, remSeed, addRun.Lines, addSeed) {
			continue
		}
		remLo, remHi, addLo, addHi := extendMatch(
			remRun.Lines, remSeed[0], remSeed[seedSize-1],
			addRun.Lines, addSeed[0], addSeed[seedSize-1],
		)
		remLo, remHi, addLo, addHi = trimUsedEdges(
			files, hit.ref, addRef, remRun.Lines, addRun.Lines,
			remLo, remHi, addLo, addHi, usedRem, usedAdd,
		)
		if remLo > remHi || addLo > addHi {
			continue
		}
		remLines := remRun.Lines[remLo : remHi+1]
		addLines := addRun.Lines[addLo : addHi+1]
		if countNonTrivial(remLines) < minMatchNonTrivial {
			continue
		}
		if anyUsed(files, hit.ref, remLines, usedRem) || anyUsed(files, addRef, addLines, usedAdd) {
			continue
		}
		linkRange(files, hit.ref, remLines, addRef, addLines, usedRem, usedAdd, index)
	}
}

func seedWindowAt(nonTriv []int, start int) []int {
	for i := 0; i+seedSize <= len(nonTriv); i++ {
		if nonTriv[i] == start {
			return nonTriv[i : i+seedSize]
		}
	}
	return nil
}

func spansEqual(rem []Line, remIdx []int, add []Line, addIdx []int) bool {
	remLo, remHi := remIdx[0], remIdx[len(remIdx)-1]
	addLo, addHi := addIdx[0], addIdx[len(addIdx)-1]
	if remHi-remLo != addHi-addLo {
		return false
	}
	for i := 0; i <= remHi-remLo; i++ {
		if Fingerprint(rem[remLo+i].Text) != Fingerprint(add[addLo+i].Text) {
			return false
		}
	}
	return true
}

func pickSeed(
	files []FileSides,
	addRef runRef,
	hits []seedHit,
	usedRem map[Key]bool,
	crossOnly bool,
) *seedHit {
	addPath := files[addRef.file].Path
	var best *seedHit
	for i := range hits {
		hit := &hits[i]
		remFile := files[hit.ref.file]
		cross := remFile.Path != addPath
		if crossOnly && !cross {
			continue
		}
		if !crossOnly && cross {
			continue
		}
		remRun := remFile.Removed[hit.ref.run]
		if hit.start >= len(remRun.Lines) {
			continue
		}
		key := Key{Path: remFile.Path, Side: SideRemoved, Line: remRun.Lines[hit.start].Line}
		if usedRem[key] {
			continue
		}
		if best == nil || betterHit(files, hit, best) {
			best = hit
		}
	}
	return best
}

func betterHit(files []FileSides, cand, best *seedHit) bool {
	candPath := files[cand.ref.file].Path
	bestPath := files[best.ref.file].Path
	if candPath != bestPath {
		return candPath < bestPath
	}
	candLine := files[cand.ref.file].Removed[cand.ref.run].Lines[cand.start].Line
	bestLine := files[best.ref.file].Removed[best.ref.run].Lines[best.start].Line
	return candLine < bestLine
}

func extendMatch(rem []Line, remLo, remHi int, add []Line, addLo, addHi int) (int, int, int, int) {
	for remHi+1 < len(rem) && addHi+1 < len(add) &&
		Fingerprint(rem[remHi+1].Text) == Fingerprint(add[addHi+1].Text) {
		remHi++
		addHi++
	}
	for remLo > 0 && addLo > 0 &&
		Fingerprint(rem[remLo-1].Text) == Fingerprint(add[addLo-1].Text) {
		remLo--
		addLo--
	}
	return remLo, remHi, addLo, addHi
}
