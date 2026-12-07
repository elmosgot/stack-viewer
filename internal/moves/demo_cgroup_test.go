package moves

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/elmosgot/stack-viewer/internal/diff"
)

func TestDemoMoveCgroupAssetDMS(t *testing.T) {
	repo := "/home/elwin/dev/asset-dms"
	if _, err := os.Stat(repo); err != nil {
		t.Skip("asset-dms not present")
	}
	base := "a7e0d8733aa1098124dc7515ec839196dfeaf3ce"
	head := "demo-move-cgroup"
	proc := "src/Service/ProcessMonitor/ProcSampler.php"
	cgroup := "src/Service/ProcessMonitor/CgroupSampler.php"
	files := []FileSides{
		Collect(proc, compareGit(t, repo, base+":"+proc, head+":"+proc)),
		Collect(cgroup, compareGit(t, repo, base+":"+cgroup, head+":"+cgroup)),
	}
	index := Build(files)
	mustLink(t, index, Key{Path: proc, Side: SideRemoved, Line: 25}, cgroup)
	mustLink(t, index, Key{Path: proc, Side: SideRemoved, Line: 84}, cgroup)
	mustLink(t, index, Key{Path: proc, Side: SideRemoved, Line: 86}, cgroup)
	mustLink(t, index, Key{Path: proc, Side: SideRemoved, Line: 104}, cgroup)
	mustLink(t, index, Key{Path: proc, Side: SideRemoved, Line: 107}, cgroup)
	mustLink(t, index, Key{Path: cgroup, Side: SideAdded, Line: 33}, proc)
	mustLink(t, index, Key{Path: cgroup, Side: SideAdded, Line: 35}, proc)
	mustLink(t, index, Key{Path: cgroup, Side: SideAdded, Line: 42}, proc)
}

func mustLink(t *testing.T, index Index, key Key, wantPath string) {
	t.Helper()
	target, ok := index.Lookup(key)
	if !ok || target.Path != wantPath {
		t.Fatalf("%v %s:%d -> ok=%v target=%v want path %s",
			key.Side, filepath.Base(key.Path), key.Line, ok, target, wantPath)
	}
}

func compareGit(t *testing.T, repo, beforeSpec, afterSpec string) []diff.Row {
	t.Helper()
	before := gitShow(t, repo, beforeSpec)
	after := gitShow(t, repo, afterSpec)
	result, err := diff.Compare(before, after, "trim")
	if err != nil {
		t.Fatal(err)
	}
	return result.Rows
}

func gitShow(t *testing.T, repo, spec string) string {
	t.Helper()
	// #nosec G204 -- test helper, repo/spec from temp fixture
	out, err := exec.CommandContext(t.Context(), "git", "-C", repo, "show", spec).Output()
	if err != nil {
		return ""
	}
	return string(out)
}
