package source

import "fmt"

// ListEntries returns left-pane sources for the repository.
func ListEntries(repo string) ([]Entry, error) {
	if !gitOK(repo, "rev-parse", "--is-inside-work-tree") {
		return nil, fmt.Errorf("%s is not a git repository", repo)
	}
	entries := make([]Entry, 0, 16)
	entries = append(entries,
		Entry{Kind: KindWorking, ID: "working", Label: "Working tree", Available: true},
		Entry{Kind: KindStaged, ID: "staged", Label: "Staged", Available: true},
	)
	entries = append(entries, listStashEntries(repo)...)
	entries = append(entries, listWorktreeEntries(repo)...)
	entries = append(entries, listBranchEntries(repo)...)
	entries = append(entries, listPREntries(repo)...)
	return entries, nil
}

// ListFiles returns changed paths for one entry.
func ListFiles(repo string, entry Entry) ([]FileInfo, error) {
	if !entry.Available {
		return nil, fmt.Errorf("%s unavailable: %s", entry.Label, entry.Reason)
	}
	var (
		files []FileInfo
		err   error
	)
	switch entry.Kind {
	case KindWorking:
		return listWorkingFiles(repo)
	case KindStaged:
		return listStagedFiles(repo)
	case KindStash:
		return listStashFiles(repo, entry.ID)
	case KindWorktree:
		files, err = listWorktreeFiles(repo, entry)
	case KindBranch:
		files, err = listBranchFiles(repo, entry.ID, entry.Base)
	case KindPR:
		files, err = listPRFiles(repo, entry.ID)
	case KindCommits:
		files, err = listCommitFiles(repo, entry.ID)
	default:
		return nil, fmt.Errorf("unknown source kind %q", entry.Kind)
	}
	if err != nil {
		return nil, err
	}
	return filterTextChanges(repo, entry, files)
}
