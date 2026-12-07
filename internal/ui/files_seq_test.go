package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestOnFilesIgnoresStaleSeq(t *testing.T) {
	model := New("/tmp")
	model.filesSeq = 2
	model.loading = true
	model.files = []source.FileInfo{{Path: "keep.php", Status: "M"}}

	next, cmd := model.onFiles(filesMsg{
		seq: 1,
		files: []source.FileInfo{
			{Path: "stale.php", Status: "A"},
		},
	})
	got := next.(Model)
	if cmd != nil {
		t.Fatal("stale filesMsg should not start follow-up cmds")
	}
	if !got.loading {
		t.Fatal("stale msg should leave loading true")
	}
	if len(got.files) != 1 || got.files[0].Path != "keep.php" {
		t.Fatalf("stale msg replaced files: %+v", got.files)
	}
}

func TestOnFilesAcceptsCurrentSeq(t *testing.T) {
	model := New("/tmp")
	model.stack = source.Stack{
		Local: []source.Entry{{
			Kind: source.KindWorking, ID: "working", Label: "Working tree", Available: true,
		}},
	}
	model.stackLoaded = true
	model.expanded = map[string]bool{localGroupKey: true}
	model.entryIdx = firstSelectableRow(model.sourceRows())
	model.filesSeq = 3
	model.loading = true

	next, cmd := model.onFiles(filesMsg{
		seq: 3,
		files: []source.FileInfo{
			{Path: "fresh.php", Status: "M"},
		},
	})
	got := next.(Model)
	if got.loading && cmd == nil {
		t.Fatal("current seq should clear loading or start diff load")
	}
	if len(got.files) != 1 || got.files[0].Path != "fresh.php" {
		t.Fatalf("files=%+v", got.files)
	}
	if cmd == nil {
		t.Fatal("expected follow-up load cmd for selected file")
	}
}

func TestBeginLoadFilesBumpsSeqAndClearsPanes(t *testing.T) {
	model := New("/tmp")
	model.filesSeq = 4
	model.files = []source.FileInfo{{Path: "old.php"}}
	model.diffStub = "stub"
	model.loading = false

	next, cmd := model.beginLoadFiles(source.Entry{
		Kind: source.KindStash, ID: "stash@{0}", Label: "stash@{0}", Available: true,
	})
	if cmd == nil {
		t.Fatal("expected loadFilesCmd")
	}
	if next.filesSeq != 5 {
		t.Fatalf("filesSeq=%d want 5", next.filesSeq)
	}
	if next.files != nil || next.diffStub != "" || !next.loading {
		t.Fatalf("expected cleared panes and loading: files=%v stub=%q loading=%v",
			next.files, next.diffStub, next.loading)
	}
}
