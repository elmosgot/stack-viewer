package source

func listStagedFiles(repo string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "diff", "--cached", "--name-status")
	if err != nil {
		return nil, err
	}
	files := parseNameStatus(out)
	unmerged, err := listUnmergedFiles(repo)
	if err != nil {
		return files, err
	}
	return mergeUnmergedInto(files, unmerged), nil
}

func loadStagedBodies(repo string, info FileInfo) (FileBodies, error) {
	if info.Status == StatusConflict || pathHasUnmergedStages(repo, info.Path) {
		return loadConflictBodies(repo, info)
	}
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	var err error
	if info.Status != StatusAdd {
		bodies.Before, err = showBlob(repo, "HEAD", info.Path)
		if err != nil {
			bodies.Before = ""
		}
	}
	if info.Status != StatusDelete {
		bodies.After, err = showIndexStage(repo, 0, info.Path)
		if err != nil {
			return bodies, err
		}
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}

func pathHasUnmergedStages(repo, path string) bool {
	stages, err := UnmergedStages(repo, path)
	return err == nil && pathUnmerged(stages)
}
