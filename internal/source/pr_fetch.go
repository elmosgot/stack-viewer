package source

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const prViewJSONFields = "number,title,headRefName,baseRefName,isDraft,reviewDecision,mergeable,statusCheckRollup"

type prFetchRow struct {
	Number      int    `json:"number"`
	Title       string `json:"title"`
	HeadRefName string `json:"headRefName"`
	BaseRefName string `json:"baseRefName"`
	prStatusFields
}

// FetchPREntry resolves any PR number (open or closed) into a selectable entry.
func FetchPREntry(repo, number string) (Entry, error) {
	n := strings.TrimSpace(number)
	if n == "" {
		return Entry{}, fmt.Errorf("empty PR number")
	}
	if _, err := strconv.Atoi(n); err != nil || n[0] == '-' || n[0] == '+' {
		return Entry{}, fmt.Errorf("invalid PR number")
	}
	if !ghAvailable() {
		return Entry{}, fmt.Errorf("gh not on PATH")
	}
	row, err := fetchPRViewRow(repo, n)
	if err != nil {
		return Entry{}, err
	}
	id := strconv.Itoa(row.Number)
	title := strings.TrimSpace(row.Title)
	label := "#" + id
	if title != "" {
		label = fmt.Sprintf("#%s %s", id, title)
	}
	info := &PRInfo{
		Number: row.Number,
		Title:  title,
		Base:   row.BaseRefName,
		Head:   row.HeadRefName,
	}
	fillPRInfoStatus(info, row.prStatusFields)
	return Entry{Kind: KindPR, ID: id, Label: label, Available: true, PR: info}, nil
}

func fetchPRViewRow(repo, number string) (prFetchRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext( // #nosec G204
		ctx, "gh", "pr", "view", number, "--json", prViewJSONFields,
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
		return prFetchRow{}, fmt.Errorf("%s", msg)
	}
	var row prFetchRow
	if err := json.Unmarshal(stdout.Bytes(), &row); err != nil {
		return prFetchRow{}, fmt.Errorf("could not parse gh output")
	}
	if row.Number < 1 {
		return prFetchRow{}, fmt.Errorf("PR not found")
	}
	return row, nil
}
