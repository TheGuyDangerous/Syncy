package fsafe

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
)

var systemFiles = []string{".DS_Store", "desktop.ini"}

func ReadMark(root *os.Root) (string, error) {
	_, err := Lstat(root, MarkFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	mark, err := root.ReadFile(MarkFile)
	return strings.TrimSpace(string(mark)), err
}

func WriteMark(root *os.Root, mark string) error {
	f, err := root.Create(MarkFile)
	if err != nil {
		return err
	}
	_, err = f.WriteString(mark + "\n")
	return errors.Join(err, f.Sync(), f.Close())
}

func Empty(root *os.Root) bool {
	entries, err := fs.ReadDir(root.FS(), ".")
	return err == nil && !slices.ContainsFunc(entries, func(e fs.DirEntry) bool {
		return !Reserved(e.Name()) && !slices.Contains(systemFiles, e.Name())
	})
}
