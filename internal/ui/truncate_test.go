package ui

import "testing"

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Fatalf("short: %q", got)
	}
	got := truncate("abcdefghij", 5)
	if len([]rune(got)) < 2 || got[len(got)-len("…"):] != "…" {
		t.Fatalf("long: %q", got)
	}
}

func TestPaneInnerWidth(t *testing.T) {
	if got := paneInnerWidth(40); got != 36 {
		t.Fatalf("got %d", got)
	}
}
