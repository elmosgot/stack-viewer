package diff

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v3/lexers"
)

// Weak Match aliases Chroma does not always pick from basename alone.
var extAliases = map[string]string{
	".mjs": "javascript",
	".cjs": "javascript",
}

// LanguageForPath returns a Chroma language name for path, or empty.
func LanguageForPath(path string) string {
	if path == "" {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(path))
	if alias, ok := extAliases[ext]; ok {
		return alias
	}
	lexer := lexers.Match(path)
	if lexer == nil {
		return ""
	}
	cfg := lexer.Config()
	if cfg == nil || cfg.Name == "" {
		return ""
	}
	if len(cfg.Aliases) > 0 {
		return cfg.Aliases[0]
	}
	return strings.ToLower(cfg.Name)
}
