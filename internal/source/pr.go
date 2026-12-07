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

const prLabel = "Pull requests"

const prListJSONFields = "number,title,headRefName,baseRefName,isDraft,reviewDecision,mergeable,statusCheckRollup"

type prRow struct {
	Number      int    `json:"number"`
	Title       string `json:"title"`
	HeadRefName string `json:"headRefName"`
	BaseRefName string `json:"baseRefName"`
	prStatusFields
}

func ghAvailable() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

func unavailablePR(reason string) []Entry {
	return []Entry{{
		Kind: KindPR, Label: prLabel, Available: false, Reason: reason,
	}}
}

func listPREntries(repo string) []Entry {
	if !ghAvailable() {
		return unavailablePR("gh not on PATH")
	}
	rows, err := fetchPRRows(repo)
	if err != nil {
		return unavailablePR(err.Error())
	}
	if len(rows) == 0 {
		return []Entry{{
			Kind: KindPR, Label: prLabel + " (none)", Available: false,
			Reason: "no open PRs",
		}}
	}
	return prEntriesFromRows(rows)
}

func fetchPRRows(repo string) ([]prRow, error) {
	if rows, ok := loadCachedPRRows(repo); ok {
		return rows, nil
	}
	rows, err := fetchPRRowsLive(repo)
	if err != nil {
		return nil, err
	}
	storeCachedPRRows(repo, rows)
	return rows, nil
}

func fetchPRRowsLive(repo string) ([]prRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(
		ctx, "gh", "pr", "list",
		"--json", prListJSONFields, "--limit", "30",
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
		return nil, fmt.Errorf("%s", msg)
	}
	var rows []prRow
	if err := json.Unmarshal(stdout.Bytes(), &rows); err != nil {
		return nil, fmt.Errorf("could not parse gh output")
	}
	return rows, nil
}

func prEntriesFromRows(rows []prRow) []Entry {
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		info := prInfoFromRow(row)
		entries = append(entries, Entry{
			Kind: KindPR, ID: fmt.Sprintf("%d", row.Number),
			Label:     fmt.Sprintf("#%d %s", row.Number, row.Title),
			Available: true, PR: info,
		})
	}
	return entries
}
