package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type prMergeCommit struct {
	Oid string `json:"oid"`
}

type prViewPayload struct {
	BaseRefName string         `json:"baseRefName"`
	HeadRefOid  string         `json:"headRefOid"`
	MergeCommit *prMergeCommit `json:"mergeCommit"`
}

func prSHAs(repo, number string) (base, head string, err error) {
	payload, err := fetchPRView(repo, number)
	if err != nil {
		return "", "", err
	}
	resolved, headAlt, fromMerge := resolveMergedPREnds(repo, payload)
	if fromMerge {
		head = pickMergedHead(payload.HeadRefOid, headAlt)
	} else {
		head = strings.TrimSpace(payload.HeadRefOid)
		if head == "" {
			return "", "", fmt.Errorf("gh pr view: empty headRefOid")
		}
		resolved, err = resolveBaseRef(repo, payload.BaseRefName)
		if err != nil {
			return "", "", err
		}
	}
	if head == "" {
		return "", "", fmt.Errorf("gh pr view: empty head")
	}
	base, err = mergeBaseOr(repo, resolved, head)
	if err != nil {
		return "", "", err
	}
	return base, head, nil
}

func mergeBaseOr(repo, a, b string) (string, error) {
	out, err := gitOutput(repo, "merge-base", a, b)
	if err != nil {
		// Unrelated histories: fall back to the requested base tip.
		return strings.TrimSpace(a), nil //nolint:nilerr
	}
	mb := strings.TrimSpace(out)
	if mb == "" {
		return strings.TrimSpace(a), nil
	}
	return mb, nil
}

func fetchPRView(repo, number string) (prViewPayload, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext( // #nosec G204
		ctx, "gh", "pr", "view", number,
		"--json", "baseRefName,headRefOid,mergeCommit",
	)
	cmd.Dir = repo
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return prViewPayload{}, fmt.Errorf("gh pr view: %s", msg)
	}
	return parsePRViewJSON(stdout.Bytes())
}

func resolveBaseRef(repo, baseRefName string) (string, error) {
	name := strings.TrimSpace(baseRefName)
	if name == "" {
		return "", fmt.Errorf("gh pr view: empty baseRefName")
	}
	if sha, err := gitOutput(repo, "rev-parse", "origin/"+name); err == nil {
		return strings.TrimSpace(sha), nil
	}
	sha, err := gitOutput(repo, "rev-parse", name)
	if err != nil {
		return "", fmt.Errorf("resolve base %q: %w", name, err)
	}
	return strings.TrimSpace(sha), nil
}

func listPRFiles(repo, number string) ([]FileInfo, error) {
	base, head, err := prSHAs(repo, number)
	if err != nil {
		return nil, err
	}
	return listRangeFiles(repo, base, head)
}

func loadPRBodies(repo, number string, info FileInfo) (FileBodies, error) {
	base, head, err := prSHAs(repo, number)
	if err != nil {
		return FileBodies{}, err
	}
	return loadRangeBodies(repo, base, head, info)
}

// parsePRViewJSON is for tests: decode the gh --json shape without calling gh.
func parsePRViewJSON(raw []byte) (prViewPayload, error) {
	var payload prViewPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return prViewPayload{}, err
	}
	return payload, nil
}
