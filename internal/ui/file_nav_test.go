package ui

import (
	"testing"

	"github.com/elmosgot/stack-viewer/internal/source"
)

func TestFocusFirstDisplayedFileSelectsUnderFirstFolder(t *testing.T) {
	files := []source.FileInfo{
		{Path: "zzz.go", Status: source.StatusModify}, // first in git order
		{Path: "a/one.go", Status: source.StatusModify},
		{Path: "a/two.go", Status: source.StatusModify},
		{Path: "b/x.go", Status: source.StatusModify},
	}
	model := Model{
		width: 100, height: 24, focus: focusFiles, files: files,
		expanded: map[string]bool{},
	}
	model.focusFirstDisplayedFile()
	if model.fileIdx != 1 {
		t.Fatalf("fileIdx=%d want 1 (a/one.go), selected=%q", model.fileIdx, model.selectedFile().Path)
	}
	if !model.expanded[pathGroupKey("files", "a")] {
		t.Fatalf("first folder should be open: %+v", model.expanded)
	}
	rows := model.fileListRows()
	if model.fileRowIdx < 0 || rows[model.fileRowIdx].file.Path != "a/one.go" {
		t.Fatalf("cursor=%d rows=%+v", model.fileRowIdx, rows)
	}
}

func TestFocusFirstDisplayedFileIgnoresRootFile(t *testing.T) {
	files := []source.FileInfo{
		{Path: ".branch-helper-default", Status: source.StatusAdd},
		{Path: ".zed/settings.json", Status: source.StatusAdd},
		{Path: "src/main.go", Status: source.StatusModify},
	}
	model := Model{
		width: 100, height: 24, focus: focusFiles, files: files,
		expanded: map[string]bool{},
	}
	model.focusFirstDisplayedFile()
	if model.selectedFile().Path != ".zed/settings.json" {
		t.Fatalf("selected=%q want .zed/settings.json fileIdx=%d", model.selectedFile().Path, model.fileIdx)
	}
	if !model.expanded[pathGroupKey("files", ".zed")] {
		t.Fatalf("first folder should be open: %+v", model.expanded)
	}
}

func TestFocusFirstDisplayedFileIgnoresUntracked(t *testing.T) {
	files := []source.FileInfo{
		{Path: "zzz-untracked.go", Status: source.StatusUntracked},
		{Path: "a/one.go", Status: source.StatusModify},
		{Path: "pkg/new.go", Status: source.StatusUntracked},
	}
	model := Model{
		width: 100, height: 24, focus: focusFiles, files: files,
		expanded: map[string]bool{},
	}
	model.focusFirstDisplayedFile()
	if model.selectedFile().Path != "a/one.go" {
		t.Fatalf("selected=%q want a/one.go", model.selectedFile().Path)
	}
	if model.expanded[filesUntrackedKey] {
		t.Fatal("untracked section should stay collapsed on open")
	}
}

func TestFocusFirstDisplayedFileCollapsesStaleUntracked(t *testing.T) {
	files := []source.FileInfo{
		{Path: ".branch-helper-default", Status: source.StatusUntracked},
		{Path: "src/main.go", Status: source.StatusModify},
		{Path: "pkg/new.go", Status: source.StatusUntracked},
	}
	model := Model{
		width: 100, height: 24, focus: focusFiles, files: files,
		expanded: map[string]bool{filesUntrackedKey: true},
	}
	model.focusFirstDisplayedFile()
	if model.selectedFile().Path != "src/main.go" {
		t.Fatalf("selected=%q want src/main.go", model.selectedFile().Path)
	}
	if model.expanded[filesUntrackedKey] {
		t.Fatal("stale Untracked expand must close when tracked files exist")
	}
}

func TestFileDisplayOrderTrackedThenUntracked(t *testing.T) {
	model := Model{
		files: []source.FileInfo{
			{Path: "zzz.go", Status: source.StatusUntracked},
			{Path: "b/x.go", Status: source.StatusModify},
			{Path: "a/one.go", Status: source.StatusModify},
			{Path: "a/new.go", Status: source.StatusUntracked},
		},
	}
	order := model.fileDisplayOrder()
	want := []string{"a/one.go", "b/x.go", "a/new.go", "zzz.go"}
	if len(order) != len(want) {
		t.Fatalf("order=%v", order)
	}
	for i, path := range want {
		if model.files[order[i]].Path != path {
			t.Fatalf("pos %d got %q want %q (order=%v)", i, model.files[order[i]].Path, path, order)
		}
	}
}

func TestExpandFilesToViewport(t *testing.T) {
	files := []source.FileInfo{
		{Path: "a/x.go", Status: source.StatusModify},
		{Path: "b/y.go", Status: source.StatusModify},
		{Path: "c/z.go", Status: source.StatusModify},
	}
	model := Model{
		width: 100, height: 24, focus: focusFiles, files: files,
		expanded: map[string]bool{},
	}
	if len(model.fileListRows()) != 3 {
		t.Fatalf("start collapsed: %+v", model.fileListRows())
	}
	model.expandFilesToViewport()
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	rows := model.fileListRows()
	if len(rows) < visible && len(rows) < 6 {
		// 3 dirs + 3 files when fully open
		t.Fatalf("expected fill toward viewport=%d got %d rows %+v", visible, len(rows), rows)
	}
	if !model.expanded[pathGroupKey("files", "a")] {
		t.Fatalf("should expand top folders: %+v", model.expanded)
	}
}

func TestExpandFilesToViewportIgnoresRootFilesForFill(t *testing.T) {
	files := []source.FileInfo{
		{Path: "root1.go", Status: source.StatusModify},
		{Path: "root2.go", Status: source.StatusModify},
		{Path: "root3.go", Status: source.StatusModify},
		{Path: "root4.go", Status: source.StatusModify},
		{Path: "root5.go", Status: source.StatusModify},
		{Path: "a/x.go", Status: source.StatusModify},
		{Path: "b/y.go", Status: source.StatusModify},
	}
	// height 19 → files pane ~5 visible rows; collapsed = 2 dirs + 5 roots.
	// Old fill used len(rows) and would stop without opening folders.
	model := Model{
		width: 100, height: 19, focus: focusFiles, files: files,
		expanded: map[string]bool{},
	}
	_, filesH := model.leftSplitHeights()
	visible := paneListRows(filesH)
	collapsed := len(model.fileListRows())
	if collapsed < visible || rowsBeforeRootFiles(model.fileListRows()) >= visible {
		t.Fatalf("fixture: collapsed=%d beforeRoot=%d visible=%d", collapsed, rowsBeforeRootFiles(model.fileListRows()), visible)
	}
	model.expandFilesToViewport()
	if !model.expanded[pathGroupKey("files", "a")] {
		t.Fatalf("should expand folders despite root files: %+v rows=%+v", model.expanded, model.fileListRows())
	}
}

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
