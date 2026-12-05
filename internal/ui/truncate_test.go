package ui

import (
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Fatalf("short: %q", got)
	}
	got := truncate("abcdefghij", 5)
	if len([]rune(got)) < 2 || got[len(got)-len("…"):] != "…" {
		t.Fatalf("long: %q", got)
	}
}

func TestShortenPathUnchangedWhenFits(t *testing.T) {
	path := "src/API/V1/DocumentController.php"
	if got := shortenPath(path, 80); got != path {
		t.Fatalf("got %q", got)
	}
}

func TestShortenPathKeepsBasename(t *testing.T) {
	path := "src/API/Controller/V1/DocumentController.php"
	got := shortenPath(path, 34)
	if got != "src/API/.../DocumentController.php" {
		t.Fatalf("got %q", got)
	}
	got = shortenPath(path, 37)
	if got != "src/API/.../V1/DocumentController.php" {
		t.Fatalf("got %q want src/API/.../V1/DocumentController.php", got)
	}
	if !strings.Contains(got, "...") {
		t.Fatalf("expected middle ellipsis: %q", got)
	}
}

func TestShortenPathFallsBackWhenBasenameTooLong(t *testing.T) {
	base := "VeryLongDocumentControllerName.php"
	got := shortenPath("src/"+base, 12)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("expected end truncate: %q", got)
	}
	if strings.Contains(got, "/") {
		t.Fatalf("expected basename-only truncate: %q", got)
	}
}

func TestPaneInnerWidth(t *testing.T) {
	if got := paneInnerWidth(40); got != 36 {
		t.Fatalf("got %d", got)
	}
}
