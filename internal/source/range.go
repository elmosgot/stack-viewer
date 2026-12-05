package source

func listRangeFiles(repo, base, tip string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "diff", "--name-status", base+"..."+tip)
	if err != nil {
		return nil, err
	}
	return parseNameStatus(out), nil
}

func loadRangeBodies(repo, base, tip string, info FileInfo) (FileBodies, error) {
	bodies := FileBodies{Path: info.Path, Status: info.Status}
	var err error
	if info.Status != StatusAdd {
		bodies.Before, err = showBlob(repo, base, info.Path)
		if err != nil {
			bodies.Before = ""
		}
	}
	if info.Status != StatusDelete {
		bodies.After, err = showBlob(repo, tip, info.Path)
		if err != nil {
			return bodies, err
		}
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}
