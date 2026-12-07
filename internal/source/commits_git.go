package source

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func commitNameStatus(repo, sha string) ([]FileInfo, error) {
	out, err := gitOutput(repo, "diff-tree", "-r", "--name-status", sha+"^", sha)
	if err != nil {
		out, err = gitOutput(repo, "diff-tree", "-r", "--name-status", "--root", sha)
		if err != nil {
			return nil, err
		}
	}
	return parseNameStatus(out), nil
}

func indexBlobOID(repo string, env []string, path string) string {
	out, err := gitEnvOutput(repo, env, "ls-files", "--stage", "--", path)
	if err != nil {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) < 2 {
		return ""
	}
	return fields[1]
}

// emptyTreeOID is the well-known SHA-1 of an empty git tree.
const emptyTreeOID = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

func gitEnv(repo string, env []string, args ...string) error {
	_, err := gitEnvOutput(repo, env, args...)
	return err
}

func gitEnvOutput(repo string, env []string, args ...string) (string, error) {
	ctx := context.Background()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", repo}, args...)...) // #nosec G204
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return string(out), nil
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
