package source

import "testing"

func TestParseNameStatus(t *testing.T) {
	out := "A\tnew.go\nM\told.go\nD\tgone.go\nU\tconflict.go\nR100\ta.go\tb.go\n"
	files := parseNameStatus(out)
	if len(files) != 5 {
		t.Fatalf("len=%d", len(files))
	}
	if files[0].Status != StatusAdd || files[0].Path != "new.go" {
		t.Fatalf("add: %+v", files[0])
	}
	if files[1].Status != StatusModify || files[1].Path != "old.go" {
		t.Fatalf("modify: %+v", files[1])
	}
	if files[2].Status != StatusDelete || files[2].Path != "gone.go" {
		t.Fatalf("delete: %+v", files[2])
	}
	if files[3].Status != StatusConflict || files[3].Path != "conflict.go" {
		t.Fatalf("conflict: %+v", files[3])
	}
	if files[4].Path != "b.go" || files[4].Status != StatusModify {
		t.Fatalf("rename: %+v", files[4])
	}
}
