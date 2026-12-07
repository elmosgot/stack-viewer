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
	rows := buildFileListRows(files, nil, true)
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
	rows := buildFileListRows(files, nil, true)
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

func TestBuildFileListRowsCommonBasePath(t *testing.T) {
	const base = "assets/js/bmi-dms-upload/src/features/bulk"
	files := []source.FileInfo{
		{Path: ".env.e2e", Status: source.StatusModify},
		{Path: ".github/workflows/docker-bases.yml", Status: source.StatusModify},
		{Path: ".github/workflows/tests-e2e.yml", Status: source.StatusModify},
		{Path: "Makefile", Status: source.StatusModify},
		{Path: base + "/FileViewer/FileViewer.tsx", Status: source.StatusModify},
		{Path: base + "/bulk/__stubs__/state.ts", Status: source.StatusModify},
		{Path: base + "/bulk/store/model.ts", Status: source.StatusModify},
		{Path: base + "/bulk/store/selectors.ts", Status: source.StatusModify},
		{Path: base + "/bulk/store/slice.ts", Status: source.StatusModify},
		{Path: base + "/steps/Step2.tsx", Status: source.StatusModify},
		{Path: base + "/wizard/BulkWizard.tsx", Status: source.StatusModify},
		{Path: "assets/js/default.js", Status: source.StatusModify},
		{Path: "config/app.yaml", Status: source.StatusModify},
	}
	rows := buildFileListRows(files, nil, true)

	assertRow := func(i int, kind fileListKind, dir string, depth, fileIdx int) {
		t.Helper()
		if i >= len(rows) {
			t.Fatalf("missing row %d (have %d)", i, len(rows))
		}
		row := rows[i]
		if row.kind != kind || row.dir != dir || row.depth != depth {
			t.Fatalf("row %d: kind=%d dir=%q depth=%d want kind=%d dir=%q depth=%d",
				i, row.kind, row.dir, row.depth, kind, dir, depth)
		}
		if kind == fileListFile && row.fileIdx != fileIdx {
			t.Fatalf("row %d fileIdx=%d want %d", i, row.fileIdx, fileIdx)
		}
	}

	assertRow(0, fileListFile, "", 0, 0) // .env.e2e
	assertRow(1, fileListDir, ".github/workflows", 0, 0)
	assertRow(2, fileListFile, "", 1, 1)
	assertRow(3, fileListFile, "", 1, 2)
	assertRow(4, fileListFile, "", 0, 3) // Makefile
	assertRow(5, fileListDir, base, 0, 0)
	assertRow(6, fileListDir, "FileViewer", 1, 0)
	assertRow(7, fileListFile, "", 2, 4)
	// nested base for bulk/__stubs__ + bulk/store
	assertRow(8, fileListDir, "bulk", 1, 0)
	assertRow(9, fileListDir, "__stubs__", 2, 0)
	assertRow(10, fileListFile, "", 3, 5)
	assertRow(11, fileListDir, "store", 2, 0)
	assertRow(12, fileListFile, "", 3, 6)
	assertRow(13, fileListFile, "", 3, 7)
	assertRow(14, fileListFile, "", 3, 8)
	assertRow(15, fileListDir, "steps", 1, 0)
	assertRow(16, fileListFile, "", 2, 9)
	assertRow(17, fileListDir, "wizard", 1, 0)
	assertRow(18, fileListFile, "", 2, 10)
	assertRow(19, fileListDir, "assets/js", 0, 0)
	assertRow(20, fileListFile, "", 1, 11)
	assertRow(21, fileListDir, "config", 0, 0)
	assertRow(22, fileListFile, "", 1, 12)
	if len(rows) != 23 {
		t.Fatalf("len=%d want 23", len(rows))
	}
}

func TestBuildFileListRowsNestedBasePath(t *testing.T) {
	const mid = "assets/js/bmi-dms-upload/src/features/bulk"
	files := []source.FileInfo{
		{Path: "assets/js/app.js", Status: source.StatusModify},
		{Path: mid + "/index.ts", Status: source.StatusModify},
		{Path: mid + "/ConfirmDialog/ConfirmDialog.tsx", Status: source.StatusModify},
		{Path: mid + "/ConfirmDialog/ConfirmDialog.test.tsx", Status: source.StatusModify},
		{Path: mid + "/__mocks__/DownloadRenderer.ts", Status: source.StatusModify},
		{Path: mid + "/FileList/FileList.tsx", Status: source.StatusModify},
	}
	rows := buildFileListRows(files, nil, true)

	assertRow := func(i int, kind fileListKind, dir string, depth, fileIdx int) {
		t.Helper()
		if i >= len(rows) {
			t.Fatalf("missing row %d (have %d)\n%+v", i, len(rows), rows)
		}
		row := rows[i]
		if row.kind != kind || row.dir != dir || row.depth != depth {
			t.Fatalf("row %d: kind=%d dir=%q depth=%d want kind=%d dir=%q depth=%d\n%+v",
				i, row.kind, row.dir, row.depth, kind, dir, depth, rows)
		}
		if kind == fileListFile && row.fileIdx != fileIdx {
			t.Fatalf("row %d fileIdx=%d want %d", i, row.fileIdx, fileIdx)
		}
	}

	assertRow(0, fileListDir, "assets/js", 0, 0)
	assertRow(1, fileListFile, "", 1, 0) // app.js under first base
	assertRow(2, fileListDir, "bmi-dms-upload/src/features/bulk", 1, 0)
	assertRow(3, fileListFile, "", 2, 1) // index.ts under second base
	assertRow(4, fileListDir, "ConfirmDialog", 2, 0)
	assertRow(5, fileListFile, "", 3, 2)
	assertRow(6, fileListFile, "", 3, 3)
	assertRow(7, fileListDir, "__mocks__", 2, 0)
	assertRow(8, fileListFile, "", 3, 4)
	assertRow(9, fileListDir, "FileList", 2, 0)
	assertRow(10, fileListFile, "", 3, 5)
	if len(rows) != 11 {
		t.Fatalf("len=%d want 11 %+v", len(rows), rows)
	}
}

func TestBuildFileListRowsSingleDirNoBase(t *testing.T) {
	files := []source.FileInfo{
		{Path: "pkg/ui/a.go"},
		{Path: "pkg/ui/b.go"},
	}
	rows := buildFileListRows(files, nil, true)
	if len(rows) != 3 {
		t.Fatalf("len=%d want 3", len(rows))
	}
	if rows[0].kind != fileListDir || rows[0].dir != "pkg/ui" || rows[0].depth != 0 {
		t.Fatalf("header=%+v", rows[0])
	}
	if rows[1].depth != 1 || rows[2].depth != 1 {
		t.Fatalf("file depths=%d,%d", rows[1].depth, rows[2].depth)
	}
}

func TestBuildFileListRowsDirEqualsBase(t *testing.T) {
	files := []source.FileInfo{
		{Path: "src/shared/a.go"},
		{Path: "src/shared/util/b.go"},
		{Path: "src/shared/util/c.go"},
	}
	rows := buildFileListRows(files, nil, true)
	// base = src/shared; first group dir == base → files at depth 1, no subheader
	if rows[0].kind != fileListDir || rows[0].dir != "src/shared" || rows[0].depth != 0 {
		t.Fatalf("base=%+v", rows[0])
	}
	if rows[1].kind != fileListFile || rows[1].depth != 1 || rows[1].fileIdx != 0 {
		t.Fatalf("file under base=%+v", rows[1])
	}
	if rows[2].kind != fileListDir || rows[2].dir != "util" || rows[2].depth != 1 {
		t.Fatalf("rel header=%+v", rows[2])
	}
	if rows[3].depth != 2 || rows[4].depth != 2 {
		t.Fatalf("nested file depths=%d,%d", rows[3].depth, rows[4].depth)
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
	rows := buildFileListRows(model.filteredFiles(), model.expanded, true)
	displayIdx := fileListDisplayIndex(rows, 0)
	if displayIdx != 1 {
		t.Fatalf("first file displayIdx=%d want 1", displayIdx)
	}
	displayIdx = fileListDisplayIndex(rows, 9)
	if displayIdx != 10 {
		t.Fatalf("last file displayIdx=%d want 10", displayIdx)
	}
	model.revealAndFocusFile(9)
	model.syncFileScroll()
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	if model.fileRowIdx < model.fileScroll || model.fileRowIdx >= model.fileScroll+visible {
		t.Fatalf("fileRow %d not in [%d,%d)", model.fileRowIdx, model.fileScroll, model.fileScroll+visible)
	}
}
