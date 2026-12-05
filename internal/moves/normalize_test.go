package moves

import "testing"

func TestNormalizeStripsWhitespace(t *testing.T) {
	got := Normalize("  foo(\n\tbar ) ")
	if got != "foo(bar)" {
		t.Fatalf("got %q", got)
	}
}

func TestIsTrivial(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"", true},
		{"}", true},
		{");", true},
		{"},", true},
		{"ab", true},
		{"abc", false},
		{"func foo()", false},
	}
	for _, tc := range cases {
		if got := IsTrivial(Normalize(tc.text)); got != tc.want {
			t.Fatalf("%q trivial=%v want %v", tc.text, got, tc.want)
		}
	}
}
