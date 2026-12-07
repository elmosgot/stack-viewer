package cache

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDirUsesBasenameAndHash(t *testing.T) {
	root := t.TempDir()
	SetRootOverride(root)
	t.Cleanup(func() { SetRootOverride("") })

	dir, err := Dir("/home/elwin/dev/asset-dms")
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(dir)
	if !strings.HasPrefix(base, "asset-dms-") {
		t.Fatalf("name=%q", base)
	}
	suf := strings.TrimPrefix(base, "asset-dms-")
	if len(suf) != 8 {
		t.Fatalf("hash len=%d in %q", len(suf), base)
	}
	if !strings.HasPrefix(dir, root) {
		t.Fatalf("dir=%q root=%q", dir, root)
	}
	again, err := Dir("/home/elwin/dev/asset-dms")
	if err != nil || again != dir {
		t.Fatalf("unstable key: %q vs %q err=%v", dir, again, err)
	}
	other, err := Dir("/other/asset-dms")
	if err != nil {
		t.Fatal(err)
	}
	if other == dir {
		t.Fatal("different abs paths must not collide")
	}
}

func TestWriteReadJSON(t *testing.T) {
	root := t.TempDir()
	SetRootOverride(root)
	t.Cleanup(func() { SetRootOverride("") })

	dir, err := EnsureDir("/tmp/demo-repo")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "sample.json")
	type payload struct {
		Name string `json:"name"`
	}
	if err := WriteJSON(path, payload{Name: "ok"}); err != nil {
		t.Fatal(err)
	}
	var got payload
	if err := ReadJSON(path, &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "ok" {
		t.Fatalf("got=%+v", got)
	}
}
