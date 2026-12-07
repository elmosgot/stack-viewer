package source

import (
	"strconv"
	"strings"
	"time"
)

type branchRefInfo struct {
	Name         string
	Upstream     string
	UpstreamGone bool
	Ahead        int
	Behind       int
	LastCommit   time.Time
}

func listBranchRefInfos(repo string) ([]branchRefInfo, error) {
	out, err := gitOutput(repo, "for-each-ref",
		"--format=%(refname:short)%00%(upstream:short)%00%(upstream:track)%00%(committerdate:unix)",
		"refs/heads",
	)
	if err != nil {
		return nil, err
	}
	return parseBranchRefInfos(out), nil
}

func parseBranchRefInfos(out string) []branchRefInfo {
	lines := nonEmptyLines(out)
	infos := make([]branchRefInfo, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "\x00")
		if len(parts) < 1 || parts[0] == "" {
			continue
		}
		info := branchRefInfo{Name: parts[0]}
		if len(parts) > 1 {
			info.Upstream = parts[1]
		}
		if len(parts) > 2 {
			info.UpstreamGone, info.Ahead, info.Behind = parseUpstreamTrack(parts[2])
		}
		if len(parts) > 3 {
			if sec, err := strconv.ParseInt(strings.TrimSpace(parts[3]), 10, 64); err == nil && sec > 0 {
				info.LastCommit = time.Unix(sec, 0).UTC()
			}
		}
		infos = append(infos, info)
	}
	return infos
}

// parseUpstreamTrack parses %(upstream:track) values such as:
//
//	"" / "[]"
//	"[gone]"
//	"[ahead 2]"
//	"[behind 3]"
//	"[ahead 2, behind 3]"
func parseUpstreamTrack(track string) (gone bool, ahead, behind int) {
	track = strings.TrimSpace(track)
	track = strings.TrimPrefix(track, "[")
	track = strings.TrimSuffix(track, "]")
	track = strings.TrimSpace(track)
	if track == "" {
		return false, 0, 0
	}
	if track == "gone" {
		return true, 0, 0
	}
	for _, part := range strings.Split(track, ",") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "ahead "):
			ahead, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(part, "ahead ")))
		case strings.HasPrefix(part, "behind "):
			behind, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(part, "behind ")))
		}
	}
	return false, ahead, behind
}

func worktreeDirty(repo, worktreePath string) bool {
	path := worktreePath
	if path == "" {
		path = repo
	}
	out, err := gitOutput(path, "status", "--porcelain")
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) != ""
}

func markDirtyWorktrees(repo string, nodes map[string]*StackNode, orphans []*StackNode) {
	seen := make(map[string]bool)
	for _, node := range nodes {
		if node == nil || node.WorktreePath == "" || seen[node.WorktreePath] {
			continue
		}
		seen[node.WorktreePath] = true
		node.Dirty = worktreeDirty(repo, node.WorktreePath)
	}
	for _, node := range orphans {
		if node == nil || node.WorktreePath == "" || seen[node.WorktreePath] {
			continue
		}
		seen[node.WorktreePath] = true
		node.Dirty = worktreeDirty(repo, node.WorktreePath)
	}
}
