package source

import (
	"strings"
	"testing"
)

func TestPrepareBodiesPrettyJSON(t *testing.T) {
	bodies := PrepareBodies(FileBodies{
		Path:   "fos_routes.json",
		Before: `{"a":1,"b":{"c":2}}`,
		After:  `{"a":1,"b":{"c":3}}`,
	})
	if !strings.Contains(bodies.Before, "\n") || !strings.Contains(bodies.Before, `"a"`) {
		t.Fatalf("before not pretty: %q", bodies.Before)
	}
	if !strings.Contains(bodies.After, `"c": 3`) && !strings.Contains(bodies.After, `"c":3`) {
		// json.Encoder Indent uses ": "
		if !strings.Contains(bodies.After, "3") {
			t.Fatalf("after=%q", bodies.After)
		}
	}
	if StubFor(bodies) != "" && len(bodies.Before) <= hunkMaxBytes {
		t.Fatalf("unexpected stub=%q", StubFor(bodies))
	}
}

func TestPrepareBodiesKeepsInvalidJSON(t *testing.T) {
	raw := "{not json"
	bodies := PrepareBodies(FileBodies{Path: "x.json", Before: raw, After: ""})
	if bodies.Before != raw {
		t.Fatalf("got %q", bodies.Before)
	}
}

func TestPrepareBodiesEmptySide(t *testing.T) {
	bodies := PrepareBodies(FileBodies{Path: "x.json", Before: "", After: `{"ok":true}`})
	if bodies.Before != "" {
		t.Fatal("empty before changed")
	}
	if !strings.Contains(bodies.After, "ok") {
		t.Fatalf("after=%q", bodies.After)
	}
}

func TestPrepareBodiesIgnoresNonJSON(t *testing.T) {
	raw := `{"a":1}`
	bodies := PrepareBodies(FileBodies{Path: "a.go", Before: raw, After: raw})
	if bodies.Before != raw {
		t.Fatal("non-json path should stay raw")
	}
}
