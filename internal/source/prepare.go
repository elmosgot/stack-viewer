package source

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
)

// PrepareBodies pretty-prints JSON sides before stubbing and comparing.
func PrepareBodies(bodies FileBodies) FileBodies {
	if !isJSONPath(bodies.Path) {
		return bodies
	}
	bodies.Before = prettyJSON(bodies.Before)
	bodies.After = prettyJSON(bodies.After)
	return bodies
}

func isJSONPath(path string) bool {
	return strings.EqualFold(filepath.Ext(normPath(path)), ".json")
}

func prettyJSON(text string) string {
	if text == "" {
		return text
	}
	var parsed any
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return text
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(parsed); err != nil {
		return text
	}
	// Encoder adds a trailing newline; keep one for stable diffs.
	return out.String()
}
