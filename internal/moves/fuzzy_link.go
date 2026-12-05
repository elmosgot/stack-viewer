package moves

func linkFuzzyPairs(
	files []FileSides,
	remRef, addRef runRef,
	remLines, addLines []Line,
	pairs []AlignPair,
	usedRem, usedAdd map[Key]bool,
	index Index,
) {
	remPath := files[remRef.file].Path
	addPath := files[addRef.file].Path
	for _, pair := range pairs {
		remLine := remLines[pair.RemIdx]
		addLine := addLines[pair.AddIdx]
		from := Key{Path: remPath, Side: SideRemoved, Line: remLine.Line}
		to := Key{Path: addPath, Side: SideAdded, Line: addLine.Line}
		if usedRem[from] || usedAdd[to] {
			continue
		}
		usedRem[from] = true
		usedAdd[to] = true
		index.linkFuzzy(from, to)
	}
}
