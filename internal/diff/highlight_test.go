package diff

import (
	"strings"
	"testing"
)

const goSnippet = "func main() {}"

func TestHighlightPlainGoAddsANSI(t *testing.T) {
	got := highlightPlain(goSnippet, "go")
	if got == goSnippet {
		t.Fatalf("expected ANSI coloring, got plain %q", got)
	}
	if !strings.Contains(got, "func") {
		t.Fatalf("missing source text: %q", got)
	}
}

func TestHighlightPlainUnknownLanguage(t *testing.T) {
	if got := highlightPlain(goSnippet, ""); got != goSnippet {
		t.Fatalf("empty lang: %q", got)
	}
	if got := highlightPlain(goSnippet, "not-a-real-lang"); got != goSnippet {
		t.Fatalf("unknown lang: %q", got)
	}
}
