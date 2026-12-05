package source

import (
	"fmt"
	"strings"
)

func listStashEntries(repo string) []Entry {
	out, err := gitOutput(repo, "stash", "list", "--format=%gd\t%s")
	if err != nil {
		return []Entry{{
			Kind: KindStash, ID: "", Label: "Stash", Available: false,
			Reason: "could not list stashes",
		}}
	}
	lines := nonEmptyLines(out)
	if len(lines) == 0 {
		return []Entry{{
			Kind: KindStash, ID: "", Label: "Stash (empty)", Available: false,
			Reason: "no stashes",
		}}
	}
	return stashEntries(lines)
}

func stashEntries(lines []string) []Entry {
	entries := make([]Entry, 0, len(lines))
	for _, line := range lines {
		stashRef, subject, _ := strings.Cut(line, "\t")
		label := stashRef
		if subject != "" {
			label = fmt.Sprintf("%s — %s", stashRef, subject)
		}
		entries = append(entries, Entry{
			Kind: KindStash, ID: stashRef, Label: label, Available: true,
		})
	}
	return entries
}

func listStashFiles(repo, stashRef string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "stash", "show", "--name-status", stashRef)
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func loadStashBodies(repo, stashRef string, info FileInfo) (FileBodies, error) {
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	parent := stashRef + "^1"
	var err error
	if info.Status != StatusAdd {
		bodies.Before, err = showBlob(repo, parent, info.Path)
		if err != nil {
			bodies.Before = ""
		}
	}
	if info.Status != StatusDelete {
		bodies.After, err = showBlob(repo, stashRef, info.Path)
		if err != nil {
			return bodies, err
		}
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}

func nonEmptyLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
