package ui

import (
	"strings"

	"github.com/elmosgot/stack-viewer/internal/source"
)

type fileListKind int

const (
	fileListDir fileListKind = iota
	fileListFile
)

type fileListRow struct {
	kind    fileListKind
	dir     string
	depth   int
	fileIdx int
	file    source.FileInfo
}

type dirGroup struct {
	dir   string
	files []int
}

func buildFileListRows(files []source.FileInfo) []fileListRow {
	groups := collectDirGroups(files)
	rows := make([]fileListRow, 0, len(files)*2)
	appendGroupedRows(&rows, files, groups, 0, "")
	return rows
}

func appendGroupedRows(rows *[]fileListRow, files []source.FileInfo, groups []dirGroup, depth int, strip string) {
	for i := 0; i < len(groups); {
		g := groups[i]
		if g.dir == "" {
			*rows = append(*rows, emitFileRows(files, g.files, depth)...)
			i++
			continue
		}
		if end, base := baseGroupRange(groups, i); end > i && isDeeperPath(base, strip) {
			*rows = append(*rows, fileListRow{
				kind: fileListDir, dir: relPath(base, strip), depth: depth,
			})
			children := groups[i:end]
			for j := 0; j < len(children); {
				if children[j].dir == base {
					*rows = append(*rows, emitFileRows(files, children[j].files, depth+1)...)
					j++
					continue
				}
				k := j + 1
				for k < len(children) && children[k].dir != base {
					k++
				}
				appendGroupedRows(rows, files, children[j:k], depth+1, base)
				j = k
			}
			i = end
			continue
		}
		*rows = append(*rows, fileListRow{
			kind: fileListDir, dir: relPath(g.dir, strip), depth: depth,
		})
		*rows = append(*rows, emitFileRows(files, g.files, depth+1)...)
		i++
	}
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

func collectDirGroups(files []source.FileInfo) []dirGroup {
	groups := make([]dirGroup, 0, len(files))
	for i, file := range files {
		dir, _ := splitFilePath(file.Path)
		if len(groups) > 0 && groups[len(groups)-1].dir == dir {
			groups[len(groups)-1].files = append(groups[len(groups)-1].files, i)
			continue
		}
		groups = append(groups, dirGroup{dir: dir, files: []int{i}})
	}
	return groups
}

// baseGroupRange finds a run of adjacent dir groups sharing a common parent.
// Returns (end, base) where groups[start:end] share base, or (start, "") if none.
func baseGroupRange(groups []dirGroup, start int) (end int, base string) {
	if start+1 >= len(groups) {
		return start, ""
	}
	a, b := groups[start].dir, groups[start+1].dir
	if a == "" || b == "" {
		return start, ""
	}
	base = commonDirPrefix(a, b)
	if base == "" {
		return start, ""
	}
	end = start + 2
	for end < len(groups) {
		dir := groups[end].dir
		if dir == "" || !hasPathPrefix(dir, base) {
			break
		}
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

func emitFileRows(files []source.FileInfo, idxs []int, depth int) []fileListRow {
	rows := make([]fileListRow, 0, len(idxs))
	for _, idx := range idxs {
		rows = append(rows, fileListRow{
			kind: fileListFile, depth: depth, fileIdx: idx, file: files[idx],
		})
	}
	return rows
}

func splitFilePath(path string) (dir, base string) {
	path = strings.ReplaceAll(path, "\\", "/")
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}

func fileListDisplayIndex(rows []fileListRow, fileIdx int) int {
	for i, row := range rows {
		if row.kind == fileListFile && row.fileIdx == fileIdx {
			return i
		}
	}
	return 0
}

func filePathBase(path string) string {
	_, base := splitFilePath(path)
	return base
}
