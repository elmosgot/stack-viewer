package moves

// trimUsedEdges shrinks an extended match so blank lines already claimed by
// an earlier pair do not poison a later island in the same run.
func trimUsedEdges(
	files []FileSides,
	remRef, addRef runRef,
	rem, add []Line,
	remLo, remHi, addLo, addHi int,
	usedRem, usedAdd map[Key]bool,
) (int, int, int, int) {
	for remLo <= remHi && addLo <= addHi {
		if lineUsed(files, remRef, rem[remLo].Line, usedRem) ||
			lineUsed(files, addRef, add[addLo].Line, usedAdd) {
			remLo++
			addLo++
			continue
		}
		break
	}
	for remHi >= remLo && addHi >= addLo {
		if lineUsed(files, remRef, rem[remHi].Line, usedRem) ||
			lineUsed(files, addRef, add[addHi].Line, usedAdd) {
			remHi--
			addHi--
			continue
		}
		break
	}
	return remLo, remHi, addLo, addHi
}
