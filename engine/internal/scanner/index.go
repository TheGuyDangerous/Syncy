package scanner

import (
	"errors"
	"io/fs"
	"strings"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

type Index struct {
	Files   map[string]FileInfo
	Failed  map[string]string
	Skipped map[string]string
	Waiting map[string]bool

	Worked   time.Duration
	settling *Settling
	memory   Memory
}

func (i *Index) Unknown(path string) bool { return Covers(i.Waiting, path) || Covers(i.Failed, path) }

func (i *Index) Gave(path string, hash hashing.Hash) bool {
	return i.settling != nil && i.settling.gave(path, hash)
}

func (i *Index) Placed(path string, info fs.FileInfo) {
	if i.settling != nil {
		i.settling.placed(path, info)
	}
}

func (i *Index) Outdated(path string) {
	if i.memory != nil {
		i.memory.Forget(path)
	}
}

func Covers[V any](unknown map[string]V, path string) bool {
	for {
		if _, ok := unknown[path]; ok {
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
	if errors.Is(err, errUnfinished) || fsafe.InUse(err) {
		i.Waiting[path] = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		i.Failed[path] = fsafe.Reason(err)
	}
}

func skipReason(kind fs.FileMode) string {
	if kind&fs.ModeSymlink != 0 {
		return fsafe.ErrLink.Error()
	}
	return "this is not a normal file"
}
