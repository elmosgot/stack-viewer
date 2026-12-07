package source

import (
	"strings"
)

func parseNameStatus(out string) []FileInfo {
	var files []FileInfo
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		status := statusFromCode(parts[0])
		path := parts[len(parts)-1]
		if strings.HasPrefix(parts[0], "R") || strings.HasPrefix(parts[0], "C") {
			if len(parts) >= 3 {
				path = parts[2]
			}
		}
		files = append(files, FileInfo{Path: normPath(path), Status: status})
	}
	return files
}

func statusFromCode(code string) Status {
	if code == "" {
		return StatusModify
	}
	switch code[0] {
	case 'A', '?':
		return StatusAdd
	case 'D':
		return StatusDelete
	case 'U':
		return StatusConflict
	default:
		return StatusModify
	}
}
