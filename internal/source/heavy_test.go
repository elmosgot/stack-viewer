package source

import "testing"

func TestMatchesHeavyAsset(t *testing.T) {
	cases := map[string]bool{
		"app.min.js":    true,
		"style.min.css": true,
		"logo.png":      true,
		"main.go":       false,
		"viewer.js":     false,
	}
	for path, want := range cases {
		if got := matchesHeavyAsset(path); got != want {
			t.Fatalf("%s: got %v want %v", path, got, want)
		}
	}
}

func TestStubForOversize(t *testing.T) {
	big := stringsRepeat("x", hunkMaxBytes+1)
	if StubFor(FileBodies{Path: "a.txt", Before: big}) != "oversize" {
		t.Fatal("expected oversize stub")
	}
}

func TestStubForForcedSkipsSize(t *testing.T) {
	big := stringsRepeat("x", hunkMaxBytes+1)
	bodies := FileBodies{Path: "a.txt", Before: big}
	if StubFor(bodies) != "oversize" {
		t.Fatal("expected oversize")
	}
	if StubForForced(bodies) != "" {
		t.Fatal("forced should allow oversize")
	}
}

func TestStubForForcedStillBlocksBinary(t *testing.T) {
	bodies := FileBodies{Path: "a.bin", Before: "a\x00b"}
	if StubForForced(bodies) != "heavy_asset" {
		t.Fatal("forced must still block null bytes")
	}
}

func TestFormatStubHint(t *testing.T) {
	if FormatStubHint("oversize") != "oversize · o open anyway" {
		t.Fatal(FormatStubHint("oversize"))
	}
	if FormatStubHint("other") != "other" {
		t.Fatal(FormatStubHint("other"))
	}
}

func stringsRepeat(s string, n int) string {
	buf := make([]byte, 0, n*len(s))
	for i := 0; i < n; i++ {
		buf = append(buf, s...)
	}
	return string(buf)
}
