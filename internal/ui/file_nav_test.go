package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFileListRowsCollapsedByDefault(t *testing.T) {
	files := []source.FileInfo{
		{Path: "pkg/ui/a.go", Status: source.StatusModify},
		{Path: "pkg/ui/b.go", Status: source.StatusModify},
	}
	rows := buildFileListRows(files, nil, false)
	if len(rows) != 1 || rows[0].kind != fileListDir || rows[0].dir != "pkg/ui" {
		t.Fatalf("want collapsed header only: %+v", rows)
	}
	if !rows[0].expandable || rows[0].nodeKey != pathGroupKey("files", "pkg/ui") {
		t.Fatalf("header=%+v", rows[0])
	}
}

func TestFileListRowsExpandShowsChildren(t *testing.T) {
	files := []source.FileInfo{
		{Path: "pkg/ui/a.go", Status: source.StatusModify},
		{Path: "pkg/ui/b.go", Status: source.StatusModify},
	}
	expanded := map[string]bool{pathGroupKey("files", "pkg/ui"): true}
	rows := buildFileListRows(files, expanded, false)
	if len(rows) != 3 {
		t.Fatalf("len=%d want 3 %+v", len(rows), rows)
	}
	if rows[1].kind != fileListFile || rows[1].fileIdx != 0 {
		t.Fatalf("first file=%+v", rows[1])
	}
}

func TestFileListRowsFilterForceOpen(t *testing.T) {
	files := []source.FileInfo{
		{Path: "pkg/ui/a.go", Status: source.StatusModify},
		{Path: "pkg/other/b.go", Status: source.StatusModify},
	}
	rows := buildFileListRows(files, nil, true)
	if len(rows) < 3 {
		t.Fatalf("forceOpen should show children: %+v", rows)
	}
}

func TestToggleFileExpand(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusFiles,
		files: []source.FileInfo{
			{Path: "pkg/ui/a.go", Status: source.StatusModify},
		},
		expanded: map[string]bool{},
	}
	rows := model.fileListRows()
	model.fileRowIdx = 0
	if rows[0].kind != fileListDir {
		t.Fatalf("want dir: %+v", rows)
	}
	next, _ := model.toggleFileExpand()
	got := next.(Model)
	if !got.expanded[pathGroupKey("files", "pkg/ui")] {
		t.Fatal("should expand")
	}
	rows = got.fileListRows()
	if len(rows) != 2 || rows[1].kind != fileListFile {
		t.Fatalf("expanded rows=%+v", rows)
	}
}

func TestRevealAndFocusFileOpensAncestors(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusFiles,
		files: []source.FileInfo{
			{Path: "pkg/ui/a.go", Status: source.StatusModify},
			{Path: "pkg/ui/b.go", Status: source.StatusModify},
		},
		fileIdx: 1,
	}
	model.revealAndFocusFile(1)
	if !model.expanded[pathGroupKey("files", "pkg/ui")] {
		t.Fatalf("ancestors not expanded: %+v", model.expanded)
	}
	rows := model.fileListRows()
	if model.fileRowIdx < 0 || model.fileRowIdx >= len(rows) || rows[model.fileRowIdx].fileIdx != 1 {
		t.Fatalf("fileRowIdx=%d rows=%+v", model.fileRowIdx, rows)
	}
}

func TestCollapseFileOrParent(t *testing.T) {
	model := Model{
		width: 80, height: 24, focus: focusFiles,
		files: []source.FileInfo{
			{Path: "pkg/ui/a.go", Status: source.StatusModify},
		},
		expanded: map[string]bool{pathGroupKey("files", "pkg/ui"): true},
	}
	model.revealAndFocusFile(0)
	next, _ := model.collapseFileOrParent()
	got := next.(Model)
	if got.fileListRows()[got.fileRowIdx].kind != fileListDir {
		t.Fatalf("should move to parent dir: idx=%d rows=%+v", got.fileRowIdx, got.fileListRows())
	}
	next, _ = got.collapseFileOrParent()
	got = next.(Model)
	if got.expanded[pathGroupKey("files", "pkg/ui")] {
		t.Fatal("should collapse folder")
	}
}
