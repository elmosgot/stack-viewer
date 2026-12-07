package source

import "testing"

func TestAggregateCI(t *testing.T) {
	if got := aggregateCI(nil); got != "" {
		t.Fatalf("empty=%q", got)
	}
	if got := aggregateCI([]prCheckItem{{Status: "COMPLETED", Conclusion: "SUCCESS"}}); got != "pass" {
		t.Fatalf("pass=%q", got)
	}
	if got := aggregateCI([]prCheckItem{
		{Status: "COMPLETED", Conclusion: "SUCCESS"},
		{Status: "COMPLETED", Conclusion: "FAILURE"},
	}); got != "fail" {
		t.Fatalf("fail=%q", got)
	}
	if got := aggregateCI([]prCheckItem{
		{Status: "COMPLETED", Conclusion: "SUCCESS"},
		{Status: "IN_PROGRESS"},
	}); got != "pending" {
		t.Fatalf("pending=%q", got)
	}
	if got := aggregateCI([]prCheckItem{{State: "FAILURE"}}); got != "fail" {
		t.Fatalf("context fail=%q", got)
	}
	if got := aggregateCI([]prCheckItem{{State: "PENDING"}}); got != "pending" {
		t.Fatalf("context pending=%q", got)
	}
	if got := aggregateCI([]prCheckItem{{State: "SUCCESS"}}); got != "pass" {
		t.Fatalf("context pass=%q", got)
	}
}

func TestMapReviewDecision(t *testing.T) {
	if mapReviewDecision("APPROVED") != "approved" {
		t.Fatal("approved")
	}
	if mapReviewDecision("CHANGES_REQUESTED") != "changes" {
		t.Fatal("changes")
	}
	if mapReviewDecision("REVIEW_REQUIRED") != "" {
		t.Fatal("empty")
	}
}

func TestFillPRInfoStatus(t *testing.T) {
	info := &PRInfo{}
	fillPRInfoStatus(info, prStatusFields{
		IsDraft: true, ReviewDecision: "APPROVED", Mergeable: "CONFLICTING",
		StatusCheckRollup: []prCheckItem{{Status: "COMPLETED", Conclusion: "SUCCESS"}},
	})
	if !info.Draft || info.Review != "approved" || info.CI != "pass" || !info.Conflict {
		t.Fatalf("%+v", info)
	}
}
