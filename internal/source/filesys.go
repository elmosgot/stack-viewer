package source

import (
	"os"
	"path/filepath"
)

func readFileUTF8(repo, path string) (string, error) {
	data, err := os.ReadFile(filepath.Join(repo, path)) // #nosec G304
	if err != nil {
		return "", err
	}
	return string(data), nil
}
