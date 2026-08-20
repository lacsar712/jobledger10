package pathsafe

import (
	"errors"
	"path/filepath"
	"strings"
)

func JoinUnder(root, rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", errors.New("empty path")
	}
	if filepath.IsAbs(rel) {
		return "", errors.New("absolute path")
	}
	cleanRoot := filepath.Clean(root)
	joined := filepath.Join(cleanRoot, rel)
	// filepath.Join cleans the result, so ".." segments in rel may
	// collapse the root prefix away and land outside root. Reject any
	// joined path that is no longer within cleanRoot.
	if joined != cleanRoot && !strings.HasPrefix(joined, cleanRoot+string(filepath.Separator)) {
		return "", errors.New("path escapes root")
	}
	return joined, nil
}
