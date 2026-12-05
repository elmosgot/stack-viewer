package lang

import (
	"path/filepath"
	"strings"
)

// BlockComment is a start/end pair for multi-line comments.
type BlockComment struct {
	Start, End string
}

// Profile describes comment and keyword rules for a language family.
type Profile struct {
	LineComments  []string
	BlockComments []BlockComment
	Quotes        []rune
	Keywords      map[string]bool
}

// ForPath returns the profile for a file path by extension.
func ForPath(path string) Profile {
	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))
	if strings.HasPrefix(base, ".env") || ext == ".env" {
		return envProfile()
	}
	switch ext {
	case ".php":
		return phpProfile()
	case ".ts", ".tsx":
		return typescriptProfile()
	case ".js", ".jsx", ".mjs", ".cjs":
		return javascriptProfile()
	case ".css", ".scss":
		return cssProfile()
	case ".html", ".htm", ".twig":
		return htmlProfile()
	case ".py":
		return pythonProfile()
	case ".rs":
		return rustProfile()
	case ".go":
		return goProfile()
	case ".c", ".h":
		return cProfile()
	case ".cpp", ".cc", ".hpp", ".hh":
		return cppProfile()
	case ".md":
		return markdownProfile()
	case ".json":
		return jsonProfile()
	case ".xml":
		return xmlProfile()
	default:
		return genericProfile()
	}
}

func keywordSet(words ...string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, w := range words {
		out[w] = true
	}
	return out
}

func cFamilyComments() ([]string, []BlockComment) {
	return []string{"//"}, []BlockComment{{Start: "/*", End: "*/"}}
}

func genericProfile() Profile {
	line, block := cFamilyComments()
	return Profile{
		LineComments: line, BlockComments: block,
		Quotes: []rune{'"', '\''}, Keywords: map[string]bool{},
	}
}
