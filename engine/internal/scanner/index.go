package scanner

import (
	"errors"
	"io/fs"
	"strings"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

type Index struct {
	Files   map[string]FileInfo
	Failed  map[string]string
	Skipped map[string]string
}

func (i *Index) Unknown(path string) bool { return Covers(i.Failed, path) }

func Covers(failed map[string]string, path string) bool {
	for {
		if _, ok := failed[path]; ok {
			return true
		}
		cut := strings.LastIndexByte(path, '/')
		if cut < 0 {
			return false
		}
		path = path[:cut]
	}
}

func (i *Index) fail(path string, err error) {
	if !errors.Is(err, fs.ErrNotExist) {
		i.Failed[path] = fsafe.Reason(err)
	}
}

func skipReason(kind fs.FileMode) string {
	if kind&fs.ModeSymlink != 0 {
		return fsafe.ErrLink.Error()
	}
	return "this is not a normal file"
}
