package ui

import "strings"

type pathListKind int

const (
	pathListDir pathListKind = iota
	pathListLeaf
)

// pathListRow is one display row from path-segment grouping (files or sources).
type pathListRow struct {
	kind    pathListKind
	dir     string // relative directory label for headers (no trailing slash)
	full    string // absolute directory path for expand keys (dirs only)
	depth   int
	pathIdx int // index into the input paths slice for leaves
}

type dirGroup struct {
	dir   string
	files []int
}

func buildPathListRows(paths []string) []pathListRow {
	groups := collectPathDirGroups(paths)
	rows := make([]pathListRow, 0, len(paths)*2)
	appendPathGroupedRows(&rows, groups, 0, "")
	return rows
}

func appendPathGroupedRows(rows *[]pathListRow, groups []dirGroup, depth int, strip string) {
	for i := 0; i < len(groups); {
		g := groups[i]
		if g.dir == "" {
			*rows = append(*rows, emitPathLeafRows(g.files, depth)...)
			i++
			continue
		}
		if end, base := baseGroupRange(groups, i); end > i && isDeeperPath(base, strip) {
			*rows = append(*rows, pathListRow{
				kind: pathListDir, dir: relPath(base, strip), full: base, depth: depth,
			})
			children := groups[i:end]
			for j := 0; j < len(children); {
				if children[j].dir == base {
					*rows = append(*rows, emitPathLeafRows(children[j].files, depth+1)...)
					j++
					continue
				}
				k := j + 1
				for k < len(children) && children[k].dir != base {
					k++
				}
				appendPathGroupedRows(rows, children[j:k], depth+1, base)
				j = k
			}
			i = end
			continue
		}
		*rows = append(*rows, pathListRow{
			kind: pathListDir, dir: relPath(g.dir, strip), full: g.dir, depth: depth,
		})
		*rows = append(*rows, emitPathLeafRows(g.files, depth+1)...)
		i++
	}
}

func emitPathLeafRows(idxs []int, depth int) []pathListRow {
	rows := make([]pathListRow, 0, len(idxs))
	for _, idx := range idxs {
		rows = append(rows, pathListRow{
			kind: pathListLeaf, depth: depth, pathIdx: idx,
		})
	}
	return rows
}

func collectPathDirGroups(paths []string) []dirGroup {
	groups := make([]dirGroup, 0, len(paths))
	for i, path := range paths {
		dir, _ := splitFilePath(path)
		if len(groups) > 0 && groups[len(groups)-1].dir == dir {
			groups[len(groups)-1].files = append(groups[len(groups)-1].files, i)
			continue
		}
		groups = append(groups, dirGroup{dir: dir, files: []int{i}})
	}
	return groups
}

func relPath(path, strip string) string {
	if strip == "" {
		return path
	}
	if path == strip {
		return ""
	}
	return strings.TrimPrefix(path, strip+"/")
}

// isDeeperPath reports whether path is a strict child of ancestor (or any
// non-empty path when ancestor is empty).
func isDeeperPath(path, ancestor string) bool {
	if path == "" {
		return false
	}
	if ancestor == "" {
		return true
	}
	return path != ancestor && hasPathPrefix(path, ancestor)
}

// baseGroupRange finds a run of adjacent dir groups sharing a common parent.
// The base is the longest common prefix of every dir in the run (lifting when a
// later group is an ancestor of an earlier deep prefix). Returns (end, base)
// where groups[start:end] share base, or (start, "") if none.
func baseGroupRange(groups []dirGroup, start int) (end int, base string) {
	if start >= len(groups) || groups[start].dir == "" {
		return start, ""
	}
	base = groups[start].dir
	end = start + 1
	for end < len(groups) {
		dir := groups[end].dir
		if dir == "" {
			break
		}
		shared := commonDirPrefix(base, dir)
		if shared == "" {
			break
		}
		base = shared
		end++
	}
	if end-start < 2 {
		return start, ""
	}
	return end, base
}

func commonDirPrefix(a, b string) string {
	as := splitPathSegments(a)
	bs := splitPathSegments(b)
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	i := 0
	for i < n && as[i] == bs[i] {
		i++
	}
	if i == 0 {
		return ""
	}
	return strings.Join(as[:i], "/")
}

func hasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func splitPathSegments(path string) []string {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func splitFilePath(path string) (dir, base string) {
	path = strings.ReplaceAll(path, "\\", "/")
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}

func filePathBase(path string) string {
	_, base := splitFilePath(path)
	return base
}

// lessPathFoldersFirst sorts paths so directory siblings precede file
// siblings at every level, then alphabetically within each kind.
func lessPathFoldersFirst(a, b string) bool {
	as := splitPathSegments(a)
	bs := splitPathSegments(b)
	n := len(as)
	if len(bs) < n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		aFile := i == len(as)-1
		bFile := i == len(bs)-1
		if aFile != bFile {
			return !aFile
		}
		if as[i] != bs[i] {
			return as[i] < bs[i]
		}
	}
	return len(as) < len(bs)
}
