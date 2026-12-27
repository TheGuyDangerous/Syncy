package fsafe

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	VersionsDir = ".syncy-versions"
	MarkFile    = ".syncy-folder"
	TempPrefix  = ".syncy-"
	TempSuffix  = ".syncy-tmp"
)

var (
	ErrUnsafePath = errors.New("fsafe: path escapes its root")
	ErrLink       = errors.New("links are not synced")
	ErrNotFolder  = errors.New("a file is in the place of a folder")
)

func Local(rel string) bool {
	return filepath.IsLocal(filepath.FromSlash(rel))
}

func Syncable(rel string) bool {
	return rel != "." && fs.ValidPath(rel) && filepath.ToSlash(rel) == rel && Local(rel) && !Reserved(rel)
}

func Reserved(rel string) bool {
	parts := strings.Split(rel, "/")
	if strings.EqualFold(strings.TrimRight(parts[0], ". "), VersionsDir) {
		return true
	}
	for _, part := range parts {
		if strings.EqualFold(strings.TrimRight(part, ". "), MarkFile) || strings.HasSuffix(strings.ToLower(part), TempSuffix) {
			return true
		}
	}
	return false
}

func Lstat(root *os.Root, rel string) (fs.FileInfo, error) {
	for i, c := range rel {
		if c != '/' {
			continue
		}
		info, err := root.Lstat(rel[:i])
		if err != nil {
			return nil, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, ErrLink
		}
		if !info.IsDir() {
			return nil, ErrNotFolder
		}
	}
	info, err := root.Lstat(rel)
	if err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return nil, ErrLink
	}
	return info, err
}

func Reason(err error) string {
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		return e.Err.Error()
	}
	if e, ok := errors.AsType[*os.LinkError](err); ok {
		return e.Err.Error()
	}
	return err.Error()
}
