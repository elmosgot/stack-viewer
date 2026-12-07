package source

import "fmt"

// LoadBodies returns before/after text for one file in an entry.
func LoadBodies(repo string, entry Entry, info FileInfo) (FileBodies, error) {
	if !entry.Available {
		return FileBodies{}, fmt.Errorf("%s unavailable: %s", entry.Label, entry.Reason)
	}
	switch entry.Kind {
	case KindWorking:
		return loadWorkingBodies(repo, info)
	case KindStaged:
		return loadStagedBodies(repo, info)
	case KindStash:
		return loadStashBodies(repo, entry.ID, info)
	case KindWorktree:
		return loadWorktreeBodies(repo, entry.ID, info)
	case KindBranch:
		return loadBranchBodies(repo, entry.ID, entry.Base, info)
	case KindPR:
		return loadPRBodies(repo, entry.ID, info)
	case KindCommits:
		return loadCommitBodies(repo, entry.ID, info)
	default:
		return FileBodies{}, fmt.Errorf("unknown source kind %q", entry.Kind)
	}
}
