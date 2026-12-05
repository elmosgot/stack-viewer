package diff

import (
	"strings"
	"testing"
)

func TestCompareTrimKeepsOnValidatingBlockBoundaries(t *testing.T) {
	before := "" +
		"            });\n" +
		"        });\n" +
		"\n" +
		"        onValidating(() => {\n" +
		"            if (!isMounted) return;\n" +
		"\n" +
		"            customFile.validating = true;\n" +
		"            setFiles((previousFiles) => [...previousFiles] as Files);\n" +
		"        });\n" +
		"\n" +
		"        onInit((session) => {\n" +
		"            x();\n" +
		"        });\n"
	after := "" +
		"            });\n" +
		"        });\n" +
		"\n" +
		"        onInit((session) => {\n" +
		"            x();\n" +
		"        });\n"

	result, err := Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}

	removed := removedLeftTexts(result.Rows)
	if len(removed) == 0 {
		t.Fatal("expected removed rows")
	}
	if !strings.Contains(removed[0], "onValidating(() => {") {
		t.Fatalf("first removed=%q want onValidating start", removed[0])
	}
	if !containsText(removed, "        });") {
		t.Fatal("expected removed closing }); of onValidating")
	}
	for _, row := range result.Rows {
		if hasKindText(row.Right, KindAdded, "") {
			continue
		}
		if joinSeg(row.Right) != "" && strings.Contains(joinSeg(row.Right), "onValidating") {
			t.Fatalf("onValidating leaked to right: %+v", row)
		}
	}
}

func TestCompareTrimKeepsFullLineCustomFileRemovals(t *testing.T) {
	before := "" +
		"        onError(() => {\n" +
		"            customFile.progress = 100;\n" +
		"            customFile.validating = false;\n" +
		"            customFile.response = message;\n" +
		"            customFile.errorMessage = message;\n" +
		"        });\n"
	after := "" +
		"        onError(() => {\n" +
		"            customFile.progress = 100;\n" +
		"            customFile.errorMessage = message;\n" +
		"        });\n"

	result, err := Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}

	found := false
	for _, row := range result.Rows {
		left := joinSeg(row.Left)
		if !strings.Contains(left, "customFile.validating = false;") {
			continue
		}
		found = true
		if joinSeg(row.Right) != "" {
			t.Fatalf("expected one-sided removal, got right=%q", joinSeg(row.Right))
		}
		if !hasKindText(row.Left, KindRemoved, "customFile.validating = false;") &&
			!containsRemoved(row.Left, "customFile.validating = false;") {
			t.Fatalf("expected full-line removed segment, got %+v", row.Left)
		}
	}
	if !found {
		t.Fatalf("missing validating row in %+v", result.Rows)
	}
}

func TestCompareTrimKeepsRemovedBlankLineAndIndentOnly(t *testing.T) {
	result, err := Compare("a\n\nb\n\nc\n", "a\n\nc\n", "trim")
	if err != nil {
		t.Fatal(err)
	}
	bRowIndex := -1
	for index, row := range result.Rows {
		if joinSeg(row.Left) == "b" && hasAnyKind(row.Left, KindRemoved) {
			bRowIndex = index
			break
		}
	}
	if bRowIndex < 0 {
		t.Fatalf("missing removed b in %+v", result.Rows)
	}
	if bRowIndex+1 >= len(result.Rows) || !hasAnyKind(result.Rows[bRowIndex+1].Left, KindRemoved) {
		t.Fatalf("expected removed blank line after b: %+v", result.Rows)
	}

	indent, err := Compare("    x = 1;\n", "  x = 1;\n", "trim")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range indent.Rows {
		if hasAnyKind(row.Left, KindRemoved) || hasAnyKind(row.Right, KindAdded) {
			t.Fatalf("indent-only should be unchanged: %+v", row)
		}
	}
}

func removedLeftTexts(rows []Row) []string {
	out := make([]string, 0)
	for _, row := range rows {
		if !hasAnyKind(row.Left, KindRemoved) {
			continue
		}
		out = append(out, joinSeg(row.Left))
	}
	return out
}

func containsText(values []string, needle string) bool {
	for _, value := range values {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}

func containsRemoved(segments []Segment, text string) bool {
	combined := ""
	for _, segment := range segments {
		if segment.Kind == KindRemoved {
			combined += segment.Text
		}
	}
	return strings.Contains(combined, text)
}

func hasAnyKind(segments []Segment, kind SegmentKind) bool {
	for _, segment := range segments {
		if segment.Kind == kind {
			return true
		}
	}
	return false
}
