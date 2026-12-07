package diff

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/elmosgot/stack-viewer/internal/source"
)

const codeSnippet = "func main() {}"

func TestFormatRows(t *testing.T) {
	rows := []Row{
		{
			Left:  []Segment{{Kind: KindRemoved, Text: "old"}},
			Right: []Segment{{Kind: KindAdded, Text: "new"}},
		},
	}
	out := FormatRows(rows, 40, "", source.StatusModify)
	if !strings.Contains(out, "old") || !strings.Contains(out, "new") {
		t.Fatalf("output=%q", out)
	}
	if !strings.Contains(out, "−") || !strings.Contains(out, "+") {
		t.Fatalf("missing gutters: %q", out)
	}
}

func TestPaintSideUsesChromaForAddedFile(t *testing.T) {
	segments := []Segment{{Kind: KindAdded, Text: "const x = 1"}}
	got := paintSide(segments, "typescript", paintModeAddedFile, "", false)
	want := highlightPlain("const x = 1", "typescript")
	if got != want {
		t.Fatalf("got=%q want=%q", got, want)
	}
}

func TestPaintSideUsesChromaForDeletedFile(t *testing.T) {
	segments := []Segment{{Kind: KindRemoved, Text: codeSnippet}}
	got := paintSide(segments, "go", paintModeDeletedFile, "", false)
	want := highlightPlain(codeSnippet, "go")
	if got != want {
		t.Fatalf("got=%q want=%q", got, want)
	}
}

func TestPaintSideKeepsDiffColorsForModifiedFile(t *testing.T) {
	segments := []Segment{
		{Kind: KindUnchanged, Text: "const "},
		{Kind: KindAdded, Text: "x"},
	}
	got := paintSide(segments, "typescript", paintModeDiff, "", false)
	if !strings.Contains(got, "const") || !strings.Contains(got, "x") {
		t.Fatalf("missing text: %q", got)
	}
	if !strings.Contains(got, addedStyle.Render("x")) {
		t.Fatalf("missing add background: %q", got)
	}
}

func TestFormatHalfColorsLineNumbersForAddedFile(t *testing.T) {
	if lineNumStyleForMode(paintModeAddedFile).GetForeground() != addedLineNumStyle.GetForeground() {
		t.Fatal("added file line numbers should use added color")
	}
}

func TestFormatDisplaySingleColumnForAddedFile(t *testing.T) {
	long := strings.Repeat("a", 40)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Right:     []Segment{{Kind: KindAdded, Text: long}},
			RightLine: 1,
		},
	}}
	out := FormatDisplay(display, 40, 1, 1, "", source.StatusAdd, 0, -1, -1, "", -1, 0, 0)
	if strings.Contains(out, "−") {
		t.Fatalf("added file should omit left gutter: %q", out)
	}
	if !strings.Contains(out, "+") {
		t.Fatalf("missing add gutter: %q", out)
	}
	sideBySideW := displayCodeWidth(40, false)
	singleW := displayCodeWidth(40, true)
	if singleW <= sideBySideW {
		t.Fatalf("single width %d should exceed side-by-side %d", singleW, sideBySideW)
	}
	plain := stripANSI(out)
	if !strings.Contains(plain, long[:singleW]) {
		t.Fatalf("expected wide code kept, plain=%q singleW=%d", plain, singleW)
	}
	modifyPlain := stripANSI(FormatDisplay(display, 40, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 0, 0))
	if len(plain) >= len(modifyPlain) {
		t.Fatalf("single column line should be shorter than two halves: single=%d dual=%d", len(plain), len(modifyPlain))
	}
}

func TestLineNumStylesHaveBackground(t *testing.T) {
	if lineNumStyle.GetBackground() != lineNumBg {
		t.Fatalf("lineNum bg=%v want %v", lineNumStyle.GetBackground(), lineNumBg)
	}
	if lineNumStyle.GetForeground() != lipgloss.Color("250") {
		t.Fatalf("lineNum fg=%v want 250", lineNumStyle.GetForeground())
	}
	if addedLineNumStyle.GetBackground() != lineNumBg {
		t.Fatal("added lineNum bg")
	}
	if removedLineNumStyle.GetBackground() != lineNumBg {
		t.Fatal("removed lineNum bg")
	}
}

func TestSideCodeWidthsEqualAndUnequal(t *testing.T) {
	left, right := SideCodeWidths(80, 0)
	if left != right {
		t.Fatalf("equal halves: left=%d right=%d", left, right)
	}
	left, right = SideCodeWidths(80, 50)
	if left == right {
		t.Fatalf("unequal should differ: left=%d right=%d", left, right)
	}
	leftTotal, rightTotal := SideHalfTotals(80, 50)
	if leftTotal+rightTotal < 80 {
		t.Fatalf("totals=%d+%d", leftTotal, rightTotal)
	}
	if leftTotal != 50 {
		t.Fatalf("leftTotal=%d want 50", leftTotal)
	}
}

func TestFormatDisplayUnequalHalfWidths(t *testing.T) {
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:      []Segment{{Kind: KindUnchanged, Text: "old"}},
			Right:     []Segment{{Kind: KindUnchanged, Text: "new"}},
			LeftLine:  1,
			RightLine: 1,
		},
	}}
	equal := stripANSI(FormatDisplay(display, 80, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 0, 0))
	wideLeft := stripANSI(FormatDisplay(display, 80, 1, 1, "", source.StatusModify, 0, -1, -1, "", -1, 0, 55))
	if len(equal) == 0 || len(wideLeft) == 0 {
		t.Fatal("empty paint")
	}
	// Unequal split still paints both sides; left half total differs from equal.
	eqLeft, _ := SideHalfTotals(80, 0)
	wideL, _ := SideHalfTotals(80, 55)
	if eqLeft == wideL {
		t.Fatalf("expected different left totals: %d vs %d", eqLeft, wideL)
	}
}

func TestFormatDisplaySingleColumnForDeletedFile(t *testing.T) {
	long := strings.Repeat("b", 40)
	display := []DisplayRow{{
		Kind: displayKindRow,
		Row: Row{
			Left:     []Segment{{Kind: KindRemoved, Text: long}},
			LeftLine: 1,
		},
	}}
	out := FormatDisplay(display, 40, 1, 1, "", source.StatusDelete, 0, -1, -1, "", -1, 0, 0)
	if strings.Contains(out, "+") {
		t.Fatalf("deleted file should omit right gutter: %q", out)
	}
	if !strings.Contains(out, "−") {
		t.Fatalf("missing remove gutter: %q", out)
	}
	plain := stripANSI(out)
	singleW := displayCodeWidth(40, true)
	if !strings.Contains(plain, long[:singleW]) {
		t.Fatalf("expected wide code kept, plain=%q", plain)
	}
}
