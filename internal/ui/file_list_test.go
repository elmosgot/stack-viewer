package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestBuildFileListRowsGroupsByDir(t *testing.T) {
	files := []source.FileInfo{
		{Path: "src/API/V1/a.php", Status: source.StatusModify},
		{Path: "src/API/V1/b.php", Status: source.StatusModify},
		{Path: "pkg/ui/panes.go", Status: source.StatusModify},
		{Path: "readme.md", Status: source.StatusModify},
	}
	rows := buildFileListRows(files)
	wantKinds := []fileListKind{
		fileListDir, fileListFile, fileListFile,
		fileListDir, fileListFile,
		fileListFile,
	}
	if len(rows) != len(wantKinds) {
		t.Fatalf("len=%d want %d (%+v)", len(rows), len(wantKinds), rows)
	}
	for i, kind := range wantKinds {
		if rows[i].kind != kind {
			t.Fatalf("row %d kind=%d want %d", i, rows[i].kind, kind)
		}
	}
	if rows[0].dir != "src/API/V1" {
		t.Fatalf("dir=%q", rows[0].dir)
	}
	if rows[1].fileIdx != 0 || rows[2].fileIdx != 1 {
		t.Fatalf("fileIdx=%d,%d", rows[1].fileIdx, rows[2].fileIdx)
	}
	if rows[3].dir != "pkg/ui" {
		t.Fatalf("dir=%q", rows[3].dir)
	}
	if rows[5].fileIdx != 3 || rows[5].file.Path != "readme.md" {
		t.Fatalf("root row=%+v", rows[5])
	}
}

func TestBuildFileListRowsRepeatsHeaderWhenDirReturns(t *testing.T) {
	files := []source.FileInfo{
		{Path: "a/x.go"},
		{Path: "b/y.go"},
		{Path: "a/z.go"},
	}
	rows := buildFileListRows(files)
	dirs := 0
	for _, row := range rows {
		if row.kind == fileListDir && row.dir == "a" {
			dirs++
		}
	}
	if dirs != 2 {
		t.Fatalf("dir a headers=%d want 2", dirs)
	}
}

func TestSyncFileScrollUsesDisplayIndex(t *testing.T) {
	files := []source.FileInfo{
		{Path: "pkg/ui/a.go", Status: source.StatusModify},
		{Path: "pkg/ui/b.go", Status: source.StatusModify},
		{Path: "pkg/ui/c.go", Status: source.StatusModify},
		{Path: "pkg/ui/d.go", Status: source.StatusModify},
		{Path: "pkg/ui/e.go", Status: source.StatusModify},
		{Path: "pkg/ui/f.go", Status: source.StatusModify},
		{Path: "pkg/ui/g.go", Status: source.StatusModify},
		{Path: "pkg/ui/h.go", Status: source.StatusModify},
		{Path: "pkg/ui/i.go", Status: source.StatusModify},
		{Path: "pkg/ui/j.go", Status: source.StatusModify},
	}
	model := Model{
		width: 100, height: 12, focus: focusFiles,
		files: files, fileIdx: 9, fileScroll: 0,
	}
	rows := buildFileListRows(model.filteredFiles())
	displayIdx := fileListDisplayIndex(rows, 0)
	if displayIdx != 1 {
		t.Fatalf("first file displayIdx=%d want 1", displayIdx)
	}
	displayIdx = fileListDisplayIndex(rows, 9)
	if displayIdx != 10 {
		t.Fatalf("last file displayIdx=%d want 10", displayIdx)
	}
	model.syncFileScroll()
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	if displayIdx < model.fileScroll || displayIdx >= model.fileScroll+visible {
		t.Fatalf("display %d not in [%d,%d)", displayIdx, model.fileScroll, model.fileScroll+visible)
	}
}
