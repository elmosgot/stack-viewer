package ui

import (
	"strings"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestBuildFileListRowsUntrackedSectionCollapsed(t *testing.T) {
	files := []source.FileInfo{
		{Path: "src/a.go", Status: source.StatusModify},
		{Path: "new.go", Status: source.StatusUntracked},
		{Path: "pkg/b.go", Status: source.StatusUntracked},
	}
	rows := buildFileListRows(files, nil, false)
	if len(rows) != 2 {
		t.Fatalf("want tracked folder + untracked header: %+v", rows)
	}
	if rows[0].kind != fileListDir || rows[0].dir != "src" {
		t.Fatalf("tracked first=%+v", rows[0])
	}
	if rows[1].kind != fileListDir || rows[1].nodeKey != filesUntrackedKey || rows[1].dir != filesUntrackedLabel {
		t.Fatalf("untracked header=%+v", rows[1])
	}
}

func TestBuildFileListRowsUntrackedSectionExpanded(t *testing.T) {
	files := []source.FileInfo{
		{Path: "src/a.go", Status: source.StatusModify},
		{Path: "new.go", Status: source.StatusUntracked},
		{Path: "pkg/b.go", Status: source.StatusUntracked},
	}
	expanded := map[string]bool{
		pathGroupKey(filesTrackedScope, "src"):   true,
		filesUntrackedKey:                        true,
		pathGroupKey(filesUntrackedScope, "pkg"): true,
	}
	rows := buildFileListRows(files, expanded, false)
	var sawUntrackedHeader, sawNew, sawPkg bool
	for _, row := range rows {
		if row.nodeKey == filesUntrackedKey {
			sawUntrackedHeader = true
		}
		if row.kind == fileListFile && row.file.Path == "new.go" {
			sawNew = true
			if row.depth < 1 {
				t.Fatalf("untracked root file depth=%d", row.depth)
			}
		}
		if row.kind == fileListFile && row.file.Path == "pkg/b.go" {
			sawPkg = true
			if row.depth < 2 {
				t.Fatalf("untracked nested depth=%d", row.depth)
			}
		}
	}
	if !sawUntrackedHeader || !sawNew || !sawPkg {
		t.Fatalf("expanded rows missing children: %+v", rows)
	}
	// Tracked path comes before untracked header.
	trackedIdx, untrackedIdx := -1, -1
	for i, row := range rows {
		if row.kind == fileListFile && row.file.Path == "src/a.go" {
			trackedIdx = i
		}
		if row.nodeKey == filesUntrackedKey {
			untrackedIdx = i
		}
	}
	if trackedIdx < 0 || untrackedIdx < 0 || trackedIdx > untrackedIdx {
		t.Fatalf("tracked should precede untracked section: tracked=%d untracked=%d rows=%+v",
			trackedIdx, untrackedIdx, rows)
	}
}

func TestBuildFileListRowsGroupsByDir(t *testing.T) {
	files := []source.FileInfo{
		{Path: "src/API/V1/a.php", Status: source.StatusModify},
		{Path: "src/API/V1/b.php", Status: source.StatusModify},
		{Path: "pkg/ui/panes.go", Status: source.StatusModify},
		{Path: "readme.md", Status: source.StatusModify},
	}
	rows := buildFileListRows(files, nil, true)
	// folders first (pkg, src), then root file
	wantKinds := []fileListKind{
		fileListDir, fileListFile,
		fileListDir, fileListFile, fileListFile,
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
	if rows[0].dir != "pkg/ui" {
		t.Fatalf("dir=%q", rows[0].dir)
	}
	if rows[1].fileIdx != 2 {
		t.Fatalf("fileIdx=%d", rows[1].fileIdx)
	}
	if rows[2].dir != "src/API/V1" {
		t.Fatalf("dir=%q", rows[2].dir)
	}
	if rows[5].fileIdx != 3 || rows[5].file.Path != "readme.md" {
		t.Fatalf("root row=%+v", rows[5])
	}
}

func TestBuildFileListRowsMergesSameDir(t *testing.T) {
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
	if dirs != 1 {
		t.Fatalf("dir a headers=%d want 1 after folders-first sort", dirs)
	}
}

func TestBuildFileListRowsFoldersBeforeRootFiles(t *testing.T) {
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
	if rows[0].kind != fileListDir || rows[0].dir != ".github/workflows" {
		t.Fatalf("first should be folder: %+v", rows[0])
	}
	rootSeen := false
	for _, row := range rows {
		if row.kind == fileListFile && row.depth == 0 {
			rootSeen = true
			continue
		}
		if rootSeen && row.kind == fileListDir && row.depth == 0 {
			t.Fatalf("folder %q after root files", row.dir)
		}
	}
	last := rows[len(rows)-1]
	if last.kind != fileListFile || last.file.Path != "Makefile" {
		t.Fatalf("last root file=%+v", last)
	}
}

func TestBuildFileListRowsNestedFoldersBeforeFiles(t *testing.T) {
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
	// LCP of the run lifts to assets/js so app.js and the bulk tree share one parent.
	assertRow(0, fileListDir, "assets/js", 0, 0)
	assertRow(1, fileListDir, "bmi-dms-upload/src/features/bulk", 1, 0)
	assertRow(2, fileListDir, "ConfirmDialog", 2, 0)
	assertRow(3, fileListFile, "", 3, 3)
	assertRow(4, fileListFile, "", 3, 2)
	assertRow(5, fileListDir, "FileList", 2, 0)
	assertRow(6, fileListFile, "", 3, 5)
	assertRow(7, fileListDir, "__mocks__", 2, 0)
	assertRow(8, fileListFile, "", 3, 4)
	assertRow(9, fileListFile, "", 2, 1)  // index.ts after subfolders
	assertRow(10, fileListFile, "", 1, 0) // app.js under assets/js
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
	// util/ folder before a.go under src/shared
	if rows[0].kind != fileListDir || rows[0].dir != "src/shared" || rows[0].depth != 0 {
		t.Fatalf("base=%+v", rows[0])
	}
	if rows[1].kind != fileListDir || rows[1].dir != "util" || rows[1].depth != 1 {
		t.Fatalf("rel header=%+v", rows[1])
	}
	if rows[2].depth != 2 || rows[3].depth != 2 {
		t.Fatalf("nested file depths=%d,%d", rows[2].depth, rows[3].depth)
	}
	if rows[4].kind != fileListFile || rows[4].depth != 1 || rows[4].fileIdx != 0 {
		t.Fatalf("file under base after folders=%+v", rows[4])
	}
}

func TestBuildFileListRowsLiftsAncestorBase(t *testing.T) {
	// folders-first puts deep cache/ before files in graphify-out/; the merge
	// base must lift to graphify-out so cache is nested, not a sibling above.
	files := []source.FileInfo{
		{Path: "graphify-out/cache/ast/v0.8.38/a.json", Status: source.StatusUntracked},
		{Path: "graphify-out/cache/stat-index.json", Status: source.StatusUntracked},
		{Path: "graphify-out/.graphify_root", Status: source.StatusUntracked},
		{Path: "ort/x.go", Status: source.StatusUntracked},
	}
	collapsed := buildFileListRows(files, map[string]bool{filesUntrackedKey: true}, false)
	var topDirs []string
	for _, row := range collapsed {
		if row.kind == fileListDir && row.depth == 1 {
			topDirs = append(topDirs, row.dir)
		}
	}
	if len(topDirs) < 2 || topDirs[0] != "graphify-out" || topDirs[1] != "ort" {
		t.Fatalf("collapsed top dirs=%v want [graphify-out ort] rows=%+v", topDirs, collapsed)
	}
	for _, dir := range topDirs {
		if dir == "graphify-out/cache" || strings.HasPrefix(dir, "graphify-out/cache/") {
			t.Fatalf("cache must not be top-level when parent collapsed: %v", topDirs)
		}
	}

	expanded := map[string]bool{
		filesUntrackedKey: true,
		pathGroupKey(filesUntrackedScope, "graphify-out"):       true,
		pathGroupKey(filesUntrackedScope, "graphify-out/cache"): true,
	}
	rows := buildFileListRows(files, expanded, false)
	var sawCacheRel, sawRootFile bool
	for _, row := range rows {
		if row.kind == fileListDir && row.dir == "cache" && row.full == "graphify-out/cache" {
			sawCacheRel = true
		}
		if row.kind == fileListFile && row.file.Path == "graphify-out/.graphify_root" {
			sawRootFile = true
		}
		if row.kind == fileListDir && row.dir == "graphify-out/cache" {
			t.Fatalf("cache should be relative under parent, got full label: %+v", row)
		}
	}
	if !sawCacheRel || !sawRootFile {
		t.Fatalf("expanded missing cache/ or .graphify_root: %+v", rows)
	}
}

func TestLessPathFoldersFirst(t *testing.T) {
	if !lessPathFoldersFirst("b/x.go", "a.go") {
		t.Fatal("folder before root file")
	}
	if !lessPathFoldersFirst("src/pkg/a.go", "src/z.go") {
		t.Fatal("subdir before sibling file")
	}
	if !lessPathFoldersFirst("a/x.go", "b/y.go") {
		t.Fatal("alpha folders")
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
