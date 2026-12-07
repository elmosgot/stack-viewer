package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WriteJSON writes v as JSON to path via a temp file + rename.
func WriteJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ReadJSON loads JSON from path into v.
func ReadJSON(path string, v any) error {
	data, err := os.ReadFile(path) // #nosec G304 -- path is under the app cache dir
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
