package diff

import (
	"strings"
	"testing"
)

func TestCompareEmbedded(t *testing.T) {
	result, err := Compare("hello\nworld\n", "hello\nthere\n", "trim")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) == 0 {
		t.Fatal("expected rows")
	}
	foundAdded := false
	for _, row := range result.Rows {
		for _, segment := range row.Right {
			if segment.Kind == KindAdded && segment.Text == "there" {
				foundAdded = true
			}
		}
	}
	if !foundAdded {
		t.Fatalf("expected added 'there' in %+v", result.Rows)
	}
}

func TestCompareDefaultPolicy(t *testing.T) {
	result, err := Compare("a\n", "b\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) == 0 {
		t.Fatal("expected rows")
	}
}

func TestCompareMidLineRenameStaysOnOneRow(t *testing.T) {
	result, err := Compare("        $linkingCache,\n", "        $requestData,\n", "trim")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 1 {
		t.Fatalf("rows=%d want 1: %+v", len(result.Rows), result.Rows)
	}
	row := result.Rows[0]
	if joinSeg(row.Left) != "        $linkingCache," {
		t.Fatalf("left=%q", joinSeg(row.Left))
	}
	if joinSeg(row.Right) != "        $requestData," {
		t.Fatalf("right=%q", joinSeg(row.Right))
	}
	if !hasKindText(row.Left, KindRemoved, "linkingCache") {
		t.Fatal("missing removed linkingCache")
	}
	if !hasKindText(row.Right, KindAdded, "requestData") {
		t.Fatal("missing added requestData")
	}
}

func TestCompareKeepsConstContinuationOnOneRightLine(t *testing.T) {
	before := "            let\n" +
		"                response: Response | null = null;\n" +
		"                try {\n" +
		"                    response = await upload(\n"
	after := "            const response = await upload(\n"
	result, err := Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}
	var constRows []Row
	for _, row := range result.Rows {
		if strings.Contains(joinSeg(row.Right), "const") {
			constRows = append(constRows, row)
		}
	}
	if len(constRows) != 1 {
		t.Fatalf("const rows=%d want 1: %+v", len(constRows), result.Rows)
	}
	right := joinSeg(constRows[0].Right)
	if !strings.Contains(right, "const response = await upload(") {
		t.Fatalf("right=%q", right)
	}
	if constRows[0].RightLine != 1 {
		t.Fatalf("rightLine=%d want 1", constRows[0].RightLine)
	}
	dupes := 0
	for _, row := range result.Rows {
		if strings.Contains(joinSeg(row.Right), "response = await upload(") {
			dupes++
		}
	}
	if dupes != 1 {
		t.Fatalf("right upload rows=%d want 1", dupes)
	}
}

func TestCompareNormalizesCRLF(t *testing.T) {
	before := "import { DocumentIcon } from 'icons';\n"
	after := "import { DocumentIcon, WarningIcon } from 'icons';\r\n"
	result, err := Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 1 {
		t.Fatalf("rows=%d want 1: %+v", len(result.Rows), result.Rows)
	}
	if hasAnyCR(result.Rows) {
		t.Fatalf("unexpected carriage return in %+v", result.Rows)
	}
	if !hasKindText(result.Rows[0].Right, KindAdded, ", WarningIcon") {
		t.Fatalf("missing WarningIcon in %+v", result.Rows[0])
	}
}

func joinSeg(segments []Segment) string {
	out := ""
	for _, segment := range segments {
		out += segment.Text
	}
	return out
}

func hasKindText(segments []Segment, kind SegmentKind, text string) bool {
	for _, segment := range segments {
		if segment.Kind == kind && segment.Text == text {
			return true
		}
	}
	return false
}

func hasAnyCR(rows []Row) bool {
	for _, row := range rows {
		if segmentsContainCR(row.Left) || segmentsContainCR(row.Right) {
			return true
		}
	}
	return false
}

func segmentsContainCR(segments []Segment) bool {
	for _, segment := range segments {
		if strings.ContainsRune(segment.Text, '\r') {
			return true
		}
	}
	return false
}
