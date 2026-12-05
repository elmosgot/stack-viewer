package source

import "testing"

func TestParsePRViewJSON(t *testing.T) {
	raw := []byte(`{"baseRefName":"main","headRefOid":"abc123","mergeCommit":{"oid":"mergeoid"}}`)
	payload, err := parsePRViewJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if payload.BaseRefName != "main" || payload.HeadRefOid != "abc123" {
		t.Fatalf("payload=%+v", payload)
	}
	if payload.MergeCommit == nil || payload.MergeCommit.Oid != "mergeoid" {
		t.Fatalf("merge=%+v", payload.MergeCommit)
	}
}

func TestParsePRViewJSONOpenPR(t *testing.T) {
	raw := []byte(`{"baseRefName":"main","headRefOid":"abc123","mergeCommit":null}`)
	payload, err := parsePRViewJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if payload.MergeCommit != nil {
		t.Fatal("expected nil mergeCommit")
	}
	_, _, ok := resolveMergedPREnds("/tmp", payload)
	if ok {
		t.Fatal("open PR should not use merge ends")
	}
}

func TestPickMergedHead(t *testing.T) {
	if got := pickMergedHead("head", "fallback"); got != "head" {
		t.Fatalf("got %q", got)
	}
	if got := pickMergedHead("", "fallback"); got != "fallback" {
		t.Fatalf("got %q", got)
	}
}
