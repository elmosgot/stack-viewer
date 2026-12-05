package diff

import "testing"

func TestLanguageForPath(t *testing.T) {
	cases := map[string]string{
		"pkg/main.go":           "go",
		"src/App.php":           "php",
		"templates/page.twig":   "twig",
		"styles/app.scss":       "scss",
		"ui/button.ts":          "ts",
		"scripts/run.mjs":       "javascript",
		"README":                "",
		"mystery.unknownextxyz": "",
		"":                      "",
	}
	for path, want := range cases {
		got := LanguageForPath(path)
		if got != want {
			t.Fatalf("%q: got %q want %q", path, got, want)
		}
	}
}
