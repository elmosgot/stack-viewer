package source

import "strings"

func listWorkingFiles(repo string) ([]FileInfo, error) {
	tracked, err := gitOutput(repo, "diff", "--name-status", "HEAD")
	if err != nil {
		tracked, err = gitOutput(repo, "diff", "--name-status")
		if err != nil {
			return nil, err
		}
	}
	files := parseNameStatus(tracked)

	untracked, err := gitOutput(repo, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return files, err
	}
	for _, line := range strings.Split(untracked, "\n") {
		path := normPath(strings.TrimSpace(line))
		if path == "" {
			continue
		}
		files = append(files, FileInfo{Path: path, Status: StatusUntracked})
	}

	unmerged, err := listUnmergedFiles(repo)
	if err != nil {
		return files, err
	}
	return mergeUnmergedInto(files, unmerged), nil
}

func loadWorkingBodies(repo string, info FileInfo) (FileBodies, error) {
	if info.Status == StatusConflict || pathHasUnmergedStages(repo, info.Path) {
		return loadConflictBodies(repo, info)
	}
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	var err error
	if !IsNewFile(info.Status) {
		bodies.Before, err = showBlob(repo, "HEAD", info.Path)
		if err != nil {
			bodies.Before = ""
		}
	}
	if info.Status != StatusDelete {
		bodies.After, err = readFileUTF8(repo, info.Path)
		if err != nil {
			return bodies, err
		}
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}
