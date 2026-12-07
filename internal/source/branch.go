package source

import (
	"fmt"
	"strings"
)

func listBranchEntries(repo string) []Entry {
	base := defaultBranch(repo)
	out, err := gitOutput(repo, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return []Entry{{
			Kind: KindBranch, Label: "Branches", Available: false,
			Reason: "could not list branches",
		}}
	}
	current, _ := gitOutput(repo, "branch", "--show-current")
	entries := branchEntries(nonEmptyLines(out), base, strings.TrimSpace(current))
	if len(entries) == 0 {
		return []Entry{{
			Kind: KindBranch, Label: "Branches (none)", Available: false,
			Reason: "no feature branches",
		}}
	}
	return entries
}

func branchEntries(names []string, base, current string) []Entry {
	entries := make([]Entry, 0, len(names))
	for _, name := range names {
		if name == base {
			continue
		}
		label := name
		if name == current {
			label = fmt.Sprintf("%s (current)", name)
		}
		entries = append(entries, Entry{
			Kind: KindBranch, ID: name, Label: label, Available: true,
		})
	}
	return entries
}

func listBranchFiles(repo, branch, base string) ([]FileInfo, error) {
	if base == "" {
		base = defaultBranch(repo)
	}
	return listRangeFiles(repo, base, branch)
}

func loadBranchBodies(repo, branch, base string, info FileInfo) (FileBodies, error) {
	if base == "" {
		base = defaultBranch(repo)
	}
	mergeBase, err := gitOutput(repo, "merge-base", base, branch)
	if err != nil {
		return loadRangeBodies(repo, base, branch, info)
	}
	return loadRangeBodies(repo, strings.TrimSpace(mergeBase), branch, info)
}
