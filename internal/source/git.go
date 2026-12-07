package source

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func gitOutput(repo string, args ...string) (string, error) {
	out, _, err := gitRun(repo, args...)
	return out, err
}

// gitOutputAllowNonZero returns stdout even when git exits non-zero (e.g. merge-file).
func gitOutputAllowNonZero(repo string, args ...string) (string, error) {
	out, stderr, err := gitRun(repo, args...)
	if out != "" {
		return out, nil
	}
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return out, nil
}

func gitRun(repo string, args ...string) (stdout, stderr string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", repo}, args...)...) // #nosec G204
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	runErr := cmd.Run()
	stdout = outBuf.String()
	stderr = errBuf.String()
	if runErr != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = runErr.Error()
		}
		return stdout, stderr, fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return stdout, stderr, nil
}

func gitOK(repo string, args ...string) bool {
	_, err := gitOutput(repo, args...)
	return err == nil
}

func defaultBranch(repo string) string {
	out, err := gitOutput(repo, "symbolic-ref", "refs/remotes/origin/HEAD")
	if err == nil {
		ref := strings.TrimSpace(out)
		const prefix = "refs/remotes/origin/"
		if strings.HasPrefix(ref, prefix) {
			return strings.TrimPrefix(ref, prefix)
		}
	}
	for _, name := range []string{"main", "master"} {
		if gitOK(repo, "rev-parse", "--verify", "refs/heads/"+name) {
			return name
		}
	}
	return "main"
}

func showBlob(repo, rev, path string) (string, error) {
	return gitOutput(repo, "show", rev+":"+path)
}
