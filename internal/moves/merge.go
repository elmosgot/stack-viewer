package moves

import "sort"

const mergeGap = 6

type mergePair struct {
	remIdx  int
	addIdx  int
	remLine int
	addLine int
	fuzzy   bool
}

type mergeGroup struct {
	remRef runRef
	addRef runRef
	pairs  []mergePair
}

func mergeFuzzyRegions(files []FileSides, index Index) {
	groups := collectMergeGroups(files, index)
	for _, group := range groups {
		for _, region := range splitMergeRegions(group.pairs) {
			if !regionHasFuzzy(region) {
				continue
			}
			applyMergeRegion(files, index, group.remRef, group.addRef, region)
		}
	}
}

func collectMergeGroups(files []FileSides, index Index) []mergeGroup {
	type key struct{ remFile, remRun, addFile, addRun int }
	byKey := map[key]*mergeGroup{}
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
		k := key{remRef.file, remRef.run, addRef.file, addRef.run}
		group := byKey[k]
		if group == nil {
			group = &mergeGroup{remRef: remRef, addRef: addRef}
			byKey[k] = group
		}
		group.pairs = append(group.pairs, mergePair{
			remIdx: remIdx, addIdx: addIdx,
			remLine: from.Line, addLine: to.Line, fuzzy: to.Fuzzy,
		})
	}
	out := make([]mergeGroup, 0, len(byKey))
	for _, group := range byKey {
		sort.Slice(group.pairs, func(i, j int) bool {
			return group.pairs[i].remIdx < group.pairs[j].remIdx
		})
		out = append(out, *group)
	}
	return out
}

func splitMergeRegions(pairs []mergePair) [][]mergePair {
	if len(pairs) == 0 {
		return nil
	}
	regions := [][]mergePair{{pairs[0]}}
	for _, pair := range pairs[1:] {
		prev := regions[len(regions)-1]
		last := prev[len(prev)-1]
		// Split only on removed-side gaps. Add-side indexes may jump when
		// the counterpart inserts lines; the fill span uses min/max addIdx.
		if pair.remIdx-last.remIdx <= mergeGap {
			regions[len(regions)-1] = append(prev, pair)
			continue
		}
		regions = append(regions, []mergePair{pair})
	}
	return regions
}

func regionHasFuzzy(pairs []mergePair) bool {
	for _, pair := range pairs {
		if pair.fuzzy {
			return true
		}
	}
	return false
}
