package source

import (
	"path/filepath"
	"strings"
)

const hunkMaxBytes = 32 * 1024

var heavySuffixes = []string{
	".map", ".wasm", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico",
	".woff", ".woff2", ".ttf", ".otf", ".eot",
}

func matchesHeavyAsset(path string) bool {
	name := strings.ToLower(filepath.Base(normPath(path)))
	if strings.HasSuffix(name, ".min.js") || strings.HasSuffix(name, ".min.css") {
		return true
	}
	for _, suffix := range heavySuffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func stubFor(path, before, after string) string {
	if matchesHeavyAsset(path) {
		return stubHeavyAsset
	}
	if len(before) > hunkMaxBytes || len(after) > hunkMaxBytes {
		return stubOversize
	}
	if hasNullByte(before, after) {
		return stubHeavyAsset
	}
	return ""
}

// StubFor returns the skip reason after prepare, or empty if the diff may run.
func StubFor(bodies FileBodies) string {
	return stubFor(bodies.Path, bodies.Before, bodies.After)
}

// StubForForced skips only binary null-byte content (used with o open anyway).
func StubForForced(bodies FileBodies) string {
	if hasNullByte(bodies.Before, bodies.After) {
		return "heavy_asset"
	}
	return ""
}

func hasNullByte(before, after string) bool {
	return strings.Contains(before, "\x00") || strings.Contains(after, "\x00")
}

func normPath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	return strings.TrimPrefix(path, "./")
}

// FormatStubHint appends the force-open hint for skip reasons the user can override.
func FormatStubHint(stub string) string {
	if stub == "oversize" || stub == "heavy_asset" {
		return stub + " · o open anyway"
	}
	return stub
}
