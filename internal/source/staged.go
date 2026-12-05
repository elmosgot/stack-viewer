package source

func listStagedFiles(repo string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "diff", "--cached", "--name-status")
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func loadStagedBodies(repo string, info FileInfo) (FileBodies, error) {
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	var err error
	if info.Status != StatusAdd {
		bodies.Before, err = showBlob(repo, "HEAD", info.Path)
		if err != nil {
			bodies.Before = ""
		}
	}
	if info.Status != StatusDelete {
		bodies.After, err = gitOutput(repo, "show", ":"+info.Path)
		if err != nil {
			return bodies, err
		}
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}
