package lang

import (
	"strings"
	"testing"
)

func TestTokenizeStripsLineComment(t *testing.T) {
	toks := Tokenize(`x = 1 # trailing`, pythonProfile())
	if len(toks) < 3 || toks[0].Text != "x" {
		t.Fatalf("toks=%v", toks)
	}
	for _, tok := range toks {
		if tok.Text == "trailing" {
			t.Fatal("comment text leaked")
		}
	}
}

func TestTokenizeKeepsStringWithHash(t *testing.T) {
	toks := Tokenize(`a = "# not comment"`, pythonProfile())
	found := false
	for _, tok := range toks {
		if tok.Kind == KindLiteral && tok.Text == `"# not comment"` {
			found = true
		}
	}
	if !found {
		t.Fatalf("toks=%v", toks)
	}
}

func TestTokenizePHPIdent(t *testing.T) {
	toks := Tokenize(`$blobName = $export->getBlobPath();`, phpProfile())
	if len(toks) < 5 {
		t.Fatalf("toks=%v", toks)
	}
	if toks[0].Text != "$blobName" || toks[0].Kind != KindIdent {
		t.Fatalf("first=%v", toks[0])
	}
}

func TestTokenizeBlockCommentHTML(t *testing.T) {
	toks := Tokenize(`<div><!-- hide -->ok</div>`, htmlProfile())
	joined := ""
	for _, tok := range toks {
		joined += tok.Text
	}
	if strings.Contains(joined, "hide") {
		t.Fatalf("joined=%q", joined)
	}
}

func TestForPathEnv(t *testing.T) {
	p := ForPath("/app/.env.local")
	if len(p.LineComments) == 0 || p.LineComments[0] != "#" {
		t.Fatalf("profile=%v", p)
	}
}
