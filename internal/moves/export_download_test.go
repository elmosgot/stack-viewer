package moves

import (
	"os"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestExportDownloadFuzzyAssetDMS(t *testing.T) {
	repo := "/home/elwin/dev/asset-dms"
	if _, err := os.Stat(repo); err != nil {
		t.Skip("asset-dms not present")
	}
	parent := "3a26c6c7026814e1f4a04f6a250fc7aed02c617d^"
	commit := "3a26c6c7026814e1f4a04f6a250fc7aed02c617d"
	crud := "src/Controller/Admin/ExportCrudController.php"
	down := "src/Controller/Admin/ExportDownloadController.php"
	files := []FileSides{
		Collect(crud, compareGit(t, repo, parent+":"+crud, commit+":"+crud)),
		Collect(down, compareGit(t, repo, parent+":"+down, commit+":"+down)),
	}
	index := Build(files)
	mustLink(t, index, Key{Path: crud, Side: SideRemoved, Line: 221}, down)
	for line := 208; line <= 236; line++ {
		target, ok := index.Lookup(Key{Path: crud, Side: SideRemoved, Line: line})
		if !ok || target.Path != down || !target.Fuzzy {
			t.Fatalf("merged rem %d: ok=%v target=%v", line, ok, target)
		}
	}
	for line := 30; line <= 55; line++ {
		target, ok := index.Lookup(Key{Path: down, Side: SideAdded, Line: line})
		if !ok || target.Path != crud || !target.Fuzzy {
			t.Fatalf("merged add %d: ok=%v target=%v", line, ok, target)
		}
	}
	rows := compareGit(t, repo, parent+":"+crud, commit+":"+crud)
	annotateTestRows(rows, crud, index)
	display := diff.CollapseUnchanged(rows)
	starts := diff.ChangeBlockStarts(display)
	movedBlocks := 0
	for _, start := range starts {
		if display[start].Row.MovedLeft || display[start].Row.MovedRight {
			movedBlocks++
		}
	}
	if movedBlocks < 1 {
		t.Fatal("expected at least one moved change block")
	}
}

func annotateTestRows(rows []diff.Row, path string, index Index) {
	oldLine, newLine := 1, 1
	for i := range rows {
		row := &rows[i]
		nums := DiffLineNumbers(*row, oldLine, newLine)
		row.MovedLeft = false
		row.MovedRight = false
		if nums.OldLine > 0 {
			if target, ok := index.Lookup(Key{
				Path: path, Side: SideRemoved, Line: nums.OldLine,
			}); ok {
				row.MovedLeft = true
				row.FuzzyLeft = target.Fuzzy
			}
		}
		if nums.NewLine > 0 {
			if target, ok := index.Lookup(Key{
				Path: path, Side: SideAdded, Line: nums.NewLine,
			}); ok {
				row.MovedRight = true
				row.FuzzyRight = target.Fuzzy
			}
		}
		oldLine, newLine = nums.NextOld, nums.NextNew
	}
}
