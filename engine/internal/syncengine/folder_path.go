package syncengine

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func checkFolderPath(f core.Folder, folders []core.Folder) error {
	if !filepath.IsAbs(f.Path) {
		return errors.New("this is not the whole path, it has to start at the top of the disk")
	}
	if err := checkReadableFolder(f.Path); err != nil {
		return err
	}
	for _, other := range folders {
		if other.ID == f.ID {
			continue
		}
		if err := checkApart(f.Path, other); err != nil {
			return err
		}
	}
	return nil
}

func checkReadableFolder(path string) error {
	info, err := os.Lstat(filepath.Clean(path))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("there is no folder at this path")
	case err != nil:
		return fmt.Errorf("this folder cannot be opened: %w", reason(err))
	case isLink(info):
		return errors.New("this path is a link, choose the folder that it leads to")
	case !info.IsDir():
		return errors.New("this path is a file, not a folder")
	}
	dir, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("this folder cannot be opened: %w", reason(err))
	}
	defer dir.Close()
	if _, err := dir.Readdirnames(1); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("this folder cannot be read: %w", reason(err))
	}
	return nil
}

func isLink(info fs.FileInfo) bool {
	junction := info.Mode()&fs.ModeIrregular != 0 && !info.IsDir()
	return junction || info.Mode()&fs.ModeSymlink != 0
}

func reason(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
