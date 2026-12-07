package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// rootOverride, when set (tests), replaces the default user cache root.
var rootOverride string

// SetRootOverride sets the cache root for tests. Pass "" to clear.
func SetRootOverride(dir string) {
	rootOverride = dir
}

// Root returns ~/.cache/stack-viewer (or the OS user cache equivalent).
func Root() (string, error) {
	if rootOverride != "" {
		return rootOverride, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "stack-viewer"), nil
}

// Dir returns the per-repo cache directory:
// <root>/<basename>-<8 hex chars of SHA-256(abs path)>.
func Dir(repo string) (string, error) {
	abs, err := filepath.Abs(repo)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	sum := sha256.Sum256([]byte(abs))
	hash := hex.EncodeToString(sum[:])[:8]
	base := filepath.Base(abs)
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "repo"
	}
	base = sanitizeBase(base)
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, fmt.Sprintf("%s-%s", base, hash)), nil
}

func sanitizeBase(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := b.String()
	if out == "" {
		return "repo"
	}
	return out
}

// EnsureDir creates the per-repo cache directory if needed.
func EnsureDir(repo string) (string, error) {
	dir, err := Dir(repo)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	return dir, nil
}
