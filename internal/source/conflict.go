package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ConflictResolve chooses how to settle an unmerged path.
type ConflictResolve int

const (
	ConflictOurs ConflictResolve = iota + 1
	ConflictTheirs
	ConflictBoth
)

// UnmergedStages maps git index stage (1=base, 2=ours, 3=theirs) to blob OID.
func UnmergedStages(repo, path string) (map[int]string, error) {
	out, err := gitOutput(repo, "ls-files", "--stage", "--", path)
	if err != nil {
		return nil, err
	}
	stages := make(map[int]string)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// mode SHA stage\tpath
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		stage, err := strconv.Atoi(fields[2])
		if err != nil || stage < 1 || stage > 3 {
			continue
		}
		stages[stage] = fields[1]
	}
	return stages, nil
}

func pathUnmerged(stages map[int]string) bool {
	return stages[1] != "" || stages[2] != "" || stages[3] != ""
}

func listUnmergedFiles(repo string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "ls-files", "-u")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var files []FileInfo
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		tab := strings.IndexByte(line, '\t')
		if tab < 0 {
			continue
		}
		path := normPath(line[tab+1:])
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		files = append(files, FileInfo{Path: path, Status: StatusConflict})
	}
	return files, nil
}

func mergeUnmergedInto(files []FileInfo, unmerged []FileInfo) []FileInfo {
	if len(unmerged) == 0 {
		return files
	}
	have := make(map[string]int, len(files))
	for i, f := range files {
		have[f.Path] = i
	}
	for _, u := range unmerged {
		if i, ok := have[u.Path]; ok {
			files[i].Status = StatusConflict
			continue
		}
		files = append(files, u)
	}
	return files
}

func showIndexStage(repo string, stage int, path string) (string, error) {
	return gitOutput(repo, "show", fmt.Sprintf(":%d:%s", stage, path))
}

func loadConflictBodies(repo string, info FileInfo) (FileBodies, error) {
	bodies := FileBodies{Path: info.Path, Status: StatusConflict}
	stages, err := UnmergedStages(repo, info.Path)
	if err != nil {
		return bodies, err
	}
	if !pathUnmerged(stages) {
		return bodies, fmt.Errorf("%s is not unmerged", info.Path)
	}
	switch {
	case stages[2] != "":
		bodies.Before, _ = showIndexStage(repo, 2, info.Path)
	case stages[1] != "":
		bodies.Before, _ = showIndexStage(repo, 1, info.Path)
	default:
		bodies.Before, _ = showBlob(repo, "HEAD", info.Path)
	}
	if after, err := readFileUTF8(repo, info.Path); err == nil {
		bodies.After = after
	} else if stages[3] != "" {
		bodies.After, _ = showIndexStage(repo, 3, info.Path)
	}
	bodies.Stub = stubFor(info.Path, bodies.Before, bodies.After)
	return bodies, nil
}

// ResolveConflict writes ours/theirs/union into path and git-adds it.
func ResolveConflict(repo, path string, how ConflictResolve) error {
	stages, err := UnmergedStages(repo, path)
	if err != nil {
		return err
	}
	if !pathUnmerged(stages) {
		return fmt.Errorf("%s is not in conflict", path)
	}
	switch how {
	case ConflictOurs:
		if err := gitExec(repo, "checkout", "--ours", "--", path); err != nil {
			return err
		}
	case ConflictTheirs:
		if err := gitExec(repo, "checkout", "--theirs", "--", path); err != nil {
			return err
		}
	case ConflictBoth:
		if err := writeUnionConflict(repo, path, stages); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown resolve mode")
	}
	return gitExec(repo, "add", "--", path)
}

func gitExec(repo string, args ...string) error {
	_, err := gitOutput(repo, args...)
	return err
}

func writeUnionConflict(repo, path string, stages map[int]string) error {
	dir, err := os.MkdirTemp("", "stack-viewer-merge-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) //nolint:errcheck

	basePath := filepath.Join(dir, "base")
	oursPath := filepath.Join(dir, "ours")
	theirsPath := filepath.Join(dir, "theirs")
	outPath := filepath.Join(repo, path)

	writeStage := func(stage int, dest string) error {
		body := ""
		if stages[stage] != "" {
			var err error
			body, err = showIndexStage(repo, stage, path)
			if err != nil {
				return err
			}
		}
		return os.WriteFile(dest, []byte(body), 0o600)
	}
	if err := writeStage(1, basePath); err != nil {
		_ = os.WriteFile(basePath, nil, 0o600)
	}
	if err := writeStage(2, oursPath); err != nil {
		return err
	}
	if err := writeStage(3, theirsPath); err != nil {
		return err
	}

	out, err := gitOutputAllowNonZero(repo, "merge-file", "--union", "-p", oursPath, basePath, theirsPath)
	if err != nil {
		ours, _ := os.ReadFile(oursPath)     // #nosec G304
		theirs, _ := os.ReadFile(theirsPath) // #nosec G304
		combined := string(ours)
		if combined != "" && !strings.HasSuffix(combined, "\n") {
			combined += "\n"
		}
		if string(theirs) != string(ours) {
			combined += string(theirs)
		}
		return os.WriteFile(outPath, []byte(combined), 0o600) // #nosec G703 -- path is a repo-relative conflict path from git
	}
	return os.WriteFile(outPath, []byte(out), 0o600) // #nosec G703 -- path is a repo-relative conflict path from git
}
