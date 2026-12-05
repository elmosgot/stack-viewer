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
		return "heavy_asset"
	}
	if len(before) > hunkMaxBytes || len(after) > hunkMaxBytes {
		return "oversize"
	}
	if strings.Contains(before, "\x00") || strings.Contains(after, "\x00") {
		return "heavy_asset"
	}
	return ""
}

func normPath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	return strings.TrimPrefix(path, "./")
}
