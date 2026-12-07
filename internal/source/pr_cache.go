package source

import (
	"path/filepath"
	"time"

	"github.com/elmosgot/stack-viewer/internal/cache"
)

const (
	prListCacheFile = "pr-list.json"
	prListCacheTTL  = 2 * time.Minute
)

type prListCache struct {
	FetchedAt time.Time `json:"fetchedAt"`
	Rows      []prRow   `json:"rows"`
}

func loadCachedPRRows(repo string) ([]prRow, bool) {
	dir, err := cache.Dir(repo)
	if err != nil {
		return nil, false
	}
	var payload prListCache
	if err := cache.ReadJSON(filepath.Join(dir, prListCacheFile), &payload); err != nil {
		return nil, false
	}
	if payload.FetchedAt.IsZero() || time.Since(payload.FetchedAt) > prListCacheTTL {
		return nil, false
	}
	return payload.Rows, true
}

func storeCachedPRRows(repo string, rows []prRow) {
	dir, err := cache.EnsureDir(repo)
	if err != nil {
		return
	}
	_ = cache.WriteJSON(filepath.Join(dir, prListCacheFile), prListCache{
		FetchedAt: time.Now().UTC(),
		Rows:      rows,
	})
}
