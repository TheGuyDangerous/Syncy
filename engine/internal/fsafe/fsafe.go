package fsafe

import (
	"errors"
	"path/filepath"
)

var ErrUnsafePath = errors.New("fsafe: path escapes its root")

func Local(rel string) bool {
	return filepath.IsLocal(filepath.FromSlash(rel))
}

func Join(base, rel string) (string, error) {
	clean := filepath.FromSlash(rel)
	if !filepath.IsLocal(clean) {
		return "", ErrUnsafePath
	}
	return filepath.Join(base, clean), nil
}
