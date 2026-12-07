package source

import "strings"

// prStatusFields are the extra gh JSON fields used for PR flags.
type prStatusFields struct {
	IsDraft           bool          `json:"isDraft"`
	ReviewDecision    string        `json:"reviewDecision"`
	Mergeable         string        `json:"mergeable"`
	StatusCheckRollup []prCheckItem `json:"statusCheckRollup"`
}

type prCheckItem struct {
	// CheckRun fields
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	// StatusContext fields
	State string `json:"state"`
}

func fillPRInfoStatus(info *PRInfo, status prStatusFields) {
	if info == nil {
		return
	}
	info.Draft = status.IsDraft
	info.Review = mapReviewDecision(status.ReviewDecision)
	info.CI = aggregateCI(status.StatusCheckRollup)
	info.Conflict = strings.EqualFold(status.Mergeable, "CONFLICTING")
}

func mapReviewDecision(decision string) string {
	switch strings.ToUpper(strings.TrimSpace(decision)) {
	case "APPROVED":
		return "approved"
	case "CHANGES_REQUESTED":
		return "changes"
	default:
		return ""
	}
}

// aggregateCI summarizes statusCheckRollup into pass/fail/pending/"".
func aggregateCI(items []prCheckItem) string {
	if len(items) == 0 {
		return ""
	}
	pending := false
	for _, item := range items {
		if isCIFail(item) {
			return "fail"
		}
		if isCIPending(item) {
			pending = true
		}
	}
	if pending {
		return "pending"
	}
	return "pass"
}

func isCIFail(item prCheckItem) bool {
	conclusion := strings.ToUpper(item.Conclusion)
	switch conclusion {
	case "FAILURE", "ERROR", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED":
		return true
	}
	state := strings.ToUpper(item.State)
	switch state {
	case "FAILURE", "ERROR", "FAILURES":
		return true
	}
	return false
}

func isCIPending(item prCheckItem) bool {
	status := strings.ToUpper(item.Status)
	switch status {
	case "PENDING", "QUEUED", "IN_PROGRESS", "EXPECTED", "WAITING", "REQUESTED":
		return true
	}
	state := strings.ToUpper(item.State)
	switch state {
	case "PENDING", "EXPECTED":
		return true
	}
	return false
}

func prInfoFromRow(row prRow) *PRInfo {
	info := &PRInfo{
		Number: row.Number,
		Title:  row.Title,
		Base:   row.BaseRefName,
		Head:   row.HeadRefName,
	}
	fillPRInfoStatus(info, row.prStatusFields)
	return info
}
