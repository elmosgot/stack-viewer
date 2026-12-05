package moves

func uniqueSeedHits(seeds map[string][]seedHit) map[string][]seedHit {
	out := make(map[string][]seedHit, len(seeds))
	for hash, hits := range seeds {
		if len(hits) == 1 {
			out[hash] = hits
		}
	}
	return out
}

func countSideSeeds(files []FileSides, added bool) map[string]int {
	counts := map[string]int{}
	for _, file := range files {
		runs := file.Removed
		if added {
			runs = file.Added
		}
		for _, run := range runs {
			nonTriv := nonTrivialIndexes(run.Lines)
			for i := 0; i+seedSize <= len(nonTriv); i++ {
				hash := seedHash(run.Lines, nonTriv[i:i+seedSize])
				counts[hash]++
			}
		}
	}
	return counts
}
