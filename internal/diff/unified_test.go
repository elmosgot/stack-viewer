package diff

import (
	"strings"
	"testing"
)

func TestExpandUnifiedUnchangedAndChange(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left:  []Segment{{Kind: KindUnchanged, Text: "keep"}},
			Right: []Segment{{Kind: KindUnchanged, Text: "keep"}},
		}},
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "x"},
				{Kind: KindRemoved, Text: "old"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "x"},
				{Kind: KindAdded, Text: "new"},
			},
		}},
		{Kind: displayKindCollapse, HiddenCount: 4},
	}
	got := ExpandUnified(display)
	if len(got) != 4 {
		t.Fatalf("len=%d want 4", len(got))
	}
	if got[0].Unified != UnifiedContext {
		t.Fatalf("context kind=%d", got[0].Unified)
	}
	if got[1].Unified != UnifiedRemoved || got[2].Unified != UnifiedAdded {
		t.Fatalf("unified should stack word replace: kinds=%d,%d", got[1].Unified, got[2].Unified)
	}
	if got[3].Kind != displayKindCollapse || got[3].HiddenCount != 4 {
		t.Fatalf("collapse=%+v", got[3])
	}
}

func TestExpandInlineReplace(t *testing.T) {
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: `"doctrine/orm": "`},
				{Kind: KindRemoved, Text: "^2.12"},
				{Kind: KindUnchanged, Text: `",`},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: `"doctrine/orm": "`},
				{Kind: KindAdded, Text: "^3.6"},
				{Kind: KindUnchanged, Text: `",`},
			},
		},
	}}
	got := ExpandInline(display)
	if len(got) != 1 || got[0].Unified != UnifiedInline {
		t.Fatalf("got=%+v", got)
	}
	merged := mergeInlineSegments(got[0].Row.Left, got[0].Row.Right)
	var plain strings.Builder
	for _, seg := range merged {
		plain.WriteString(seg.Text)
	}
	if plain.String() != `"doctrine/orm": "^2.12^3.6",` {
		t.Fatalf("merged=%q", plain.String())
	}
	if merged[1].Kind != KindRemoved || merged[1].Text != "^2.12" {
		t.Fatalf("removed span=%+v", merged[1])
	}
	if merged[2].Kind != KindAdded || merged[2].Text != "^3.6" {
		t.Fatalf("added span=%+v", merged[2])
	}
}

func TestExpandUnifiedGroupsOneSidedRemovesThenAdds(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{{Kind: KindRemoved, Text: "old1"}},
		}},
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{{Kind: KindRemoved, Text: "old2"}},
		}},
		{Kind: displayKindRow, Row: Row{
			Right: []Segment{{Kind: KindAdded, Text: "new1"}},
		}},
		{Kind: displayKindRow, Row: Row{
			Right: []Segment{{Kind: KindAdded, Text: "new2"}},
		}},
	}
	got := ExpandUnified(display)
	if len(got) != 4 {
		t.Fatalf("len=%d want 4", len(got))
	}
	want := []UnifiedKind{UnifiedRemoved, UnifiedRemoved, UnifiedAdded, UnifiedAdded}
	for i, w := range want {
		if got[i].Unified != w {
			t.Fatalf("i=%d kind=%d want %d", i, got[i].Unified, w)
		}
	}
}

func TestExpandUnifiedWholeLineStaysStacked(t *testing.T) {
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:  []Segment{{Kind: KindRemoved, Text: "oldFn()"}},
			Right: []Segment{{Kind: KindAdded, Text: "newFn()"}},
		},
	}}
	for _, expand := range []func([]DisplayRow) []DisplayRow{ExpandUnified, ExpandInline} {
		got := expand(display)
		if len(got) != 2 {
			t.Fatalf("len=%d want 2", len(got))
		}
		if got[0].Unified != UnifiedRemoved || got[1].Unified != UnifiedAdded {
			t.Fatalf("kinds=%d,%d", got[0].Unified, got[1].Unified)
		}
	}
}

func TestExpandInlineSplitsMovedRun(t *testing.T) {
	display := []DisplayRow{
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "x"},
				{Kind: KindRemoved, Text: "a"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "x"},
				{Kind: KindAdded, Text: "b"},
			},
		}},
		{Kind: displayKindRow, Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "y"},
				{Kind: KindRemoved, Text: "old"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "y"},
				{Kind: KindAdded, Text: "new"},
			},
			MovedLeft: true, MovedRight: true,
		}},
	}
	got := ExpandInline(display)
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	if got[0].Unified != UnifiedInline || got[1].Unified != UnifiedInline {
		t.Fatalf("kinds=%d,%d", got[0].Unified, got[1].Unified)
	}
	if got[1].Row.MovedLeft != true || got[1].Row.MovedRight != true {
		t.Fatal("moved flags should survive expand")
	}
}

func TestFormatDisplayInlinePaintsMerged(t *testing.T) {
	forceColorProfile(t)
	display := ExpandInline([]DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindRemoved, Text: "old"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindAdded, Text: "new"},
			},
		},
	}})
	out := FormatDisplayUnified(display, 80, 1, 1, "a.go", 0, -1, -1, "", -1, 0)
	plain := stripANSI(out)
	if strings.Count(plain, "\n") != 0 {
		t.Fatalf("inline replace should be one line: %q", plain)
	}
	if !strings.Contains(plain, "const oldnew") {
		t.Fatalf("expected merged plain text, got %q", plain)
	}
	if !strings.Contains(out, removedStyle.Render("old")) {
		t.Fatalf("missing remove paint: %q", out)
	}
	if !strings.Contains(out, addedStyle.Render("new")) {
		t.Fatalf("missing add paint: %q", out)
	}
}

func TestFormatDisplayUnifiedWordDiffKeepsBackgrounds(t *testing.T) {
	forceColorProfile(t)
	display := ExpandUnified([]DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindRemoved, Text: "old"},
			},
			Right: []Segment{
				{Kind: KindUnchanged, Text: "const "},
				{Kind: KindAdded, Text: "new"},
			},
			LeftLine:  1,
			RightLine: 1,
		},
	}})
	out := FormatDisplayUnified(display, 80, 1, 1, "file.ts", 0, -1, -1, "", -1, 0)
	if !strings.Contains(out, removedStyle.Render("old")) {
		t.Fatalf("word-diff should keep remove background: %q", out)
	}
	if !strings.Contains(out, addedStyle.Render("new")) {
		t.Fatalf("word-diff should keep add background: %q", out)
	}
	plain := stripANSI(out)
	if strings.Count(plain, "\n") != 1 {
		t.Fatalf("unified word replace should stack two lines: %q", plain)
	}
}

func TestFormatDisplayUnifiedWholeLineUsesChroma(t *testing.T) {
	forceColorProfile(t)
	display := ExpandUnified([]DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindRemoved, Text: "oldFn()"}},
			Right:     []Segment{{Kind: KindAdded, Text: "newFn()"}},
			LeftLine:  1,
			RightLine: 1,
		},
	}})
	out := FormatDisplayUnified(display, 80, 1, 1, "main.go", 0, -1, -1, "", -1, 0)
	if strings.Contains(out, removedStyle.Render("oldFn()")) {
		t.Fatalf("whole removed line should not use remove background: %q", out)
	}
	if strings.Contains(out, addedStyle.Render("newFn()")) {
		t.Fatalf("whole added line should not use add background: %q", out)
	}
	if !strings.Contains(out, removedGutterStyle.Render(" − ")) {
		t.Fatalf("missing colored remove gutter: %q", out)
	}
	if !strings.Contains(out, addedGutterStyle.Render(" + ")) {
		t.Fatalf("missing colored add gutter: %q", out)
	}
	wantLeft := highlightPlain("oldFn()", "go")
	wantRight := highlightPlain("newFn()", "go")
	if !strings.Contains(out, wantLeft) || !strings.Contains(out, wantRight) {
		t.Fatalf("expected chroma code, out=%q left=%q right=%q", out, wantLeft, wantRight)
	}
}
