package daemon

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
)

const watchRetryTime = 10 * time.Minute

type folderWatch struct {
	path  string
	place os.FileInfo
	began time.Time
	stop  context.CancelFunc
	ended chan struct{}
	err   error
}

func newFolderWatch(f core.Folder, stop context.CancelFunc) *folderWatch {
	w := &folderWatch{path: f.Path, began: time.Now(), stop: stop, ended: make(chan struct{})}
	if place, err := os.Stat(f.Path); err == nil && os.SameFile(place, place) {
		w.place = place
	}
	return w
}

func (w *folderWatch) stillGood(f core.Folder) bool {
	if w.path != f.Path || w.place == nil {
		return false
	}
	select {
	case <-w.ended:
		return errors.Is(w.err, fswatch.ErrTooMany) && time.Since(w.began) < watchRetryTime
	default:
	}
	now, err := os.Stat(f.Path)
	return err == nil && os.SameFile(w.place, now)
}
