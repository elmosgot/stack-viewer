package source

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/elmosgot/stack-viewer/internal/cache"
)

func TestPRListCacheRoundTrip(t *testing.T) {
	root := t.TempDir()
	cache.SetRootOverride(root)
	t.Cleanup(func() { cache.SetRootOverride("") })

	repo := filepath.Join(t.TempDir(), "asset-dms")
	rows := []prRow{{
		Number: 7, Title: "demo", HeadRefName: "feature/x", BaseRefName: "main",
	}}
	storeCachedPRRows(repo, rows)
	got, ok := loadCachedPRRows(repo)
	if !ok {
		t.Fatal("expected cache hit")
	}
	if len(got) != 1 || got[0].Number != 7 || got[0].Title != "demo" {
		t.Fatalf("got=%+v", got)
	}

	dir, err := cache.Dir(repo)
	if err != nil {
		t.Fatal(err)
	}
	stale := prListCache{
		FetchedAt: time.Now().UTC().Add(-prListCacheTTL - time.Second),
		Rows:      rows,
	}
	if err := cache.WriteJSON(filepath.Join(dir, prListCacheFile), stale); err != nil {
		t.Fatal(err)
	}
	if _, ok := loadCachedPRRows(repo); ok {
		t.Fatal("stale cache must miss")
	}
}
