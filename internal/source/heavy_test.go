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
	if stubFor("a.txt", big, "") != "oversize" {
		t.Fatal("expected oversize stub")
	}
}

func stringsRepeat(s string, n int) string {
	buf := make([]byte, 0, n*len(s))
	for i := 0; i < n; i++ {
		buf = append(buf, s...)
	}
	return string(buf)
}
