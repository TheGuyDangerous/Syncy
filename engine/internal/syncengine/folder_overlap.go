package syncengine

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func checkApart(path string, other core.Folder) error {
	name := other.Label
	if name == "" {
		name = other.ID
	}
	mine, theirs := realPath(path), realPath(other.Path)
	inside, around := within(mine, theirs), within(theirs, mine)
	switch {
	case inside && around:
		return fmt.Errorf("this folder is already synced as %q", name)
	case inside:
		return fmt.Errorf("this folder is inside %q, which is already synced", name)
	case around:
		return fmt.Errorf("this folder contains %q, which is already synced", name)
	}
	return nil
}

func realPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

func within(path, folder string) bool {
	for {
		if sameFolder(path, folder) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

func sameFolder(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}
