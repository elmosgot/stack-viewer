package ui

import "github.com/elmosgot/stack-viewer/internal/source"

// sourceGroup is the F1–F4 left-pane filter.
type sourceGroup int

const (
	groupLocal sourceGroup = iota
	groupWorktree
	groupBranch
	groupPR
)

func (group sourceGroup) title() string {
	switch group {
	case groupWorktree:
		return "Worktrees"
	case groupBranch:
		return "Branches"
	case groupPR:
		return "PRs"
	default:
		return "Local"
	}
}

func filterEntries(entries []source.Entry, group sourceGroup) []source.Entry {
	out := make([]source.Entry, 0, len(entries))
	for _, entry := range entries {
		if kindInGroup(entry.Kind, group) {
			out = append(out, entry)
		}
	}
	return out
}

func kindInGroup(kind source.Kind, group sourceGroup) bool {
	switch group {
	case groupLocal:
		return kind == source.KindWorking ||
			kind == source.KindStaged ||
			kind == source.KindStash
	case groupWorktree:
		return kind == source.KindWorktree
	case groupBranch:
		return kind == source.KindBranch
	case groupPR:
		return kind == source.KindPR
	default:
		return false
	}
}

func groupFromKey(key string) (sourceGroup, bool) {
	switch key {
	case "f1":
		return groupLocal, true
	case "f2":
		return groupWorktree, true
	case "f3":
		return groupBranch, true
	case "f4":
		return groupPR, true
	default:
		return 0, false
	}
}
