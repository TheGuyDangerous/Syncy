//go:build !windows

package fswatch

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/fsnotify/fsnotify"
)

var (
	inUse atomic.Int64
	limit = systemLimit
)

type tree struct {
	*Watcher
	fsw   *fsnotify.Watcher
	count int64
}

func (w *Watcher) open() (run func() error, err error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, tooMany(err)
	}
	t := &tree{Watcher: w, fsw: fsw}
	if err := t.add(w.root); err != nil {
		t.close()
		return nil, err
	}
	return t.run, nil
}

func (t *tree) close() {
	_ = t.fsw.Close()
	_ = t.take(-t.count)
}

func (t *tree) add(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			return nil
		}
		if err == nil && t.ignores(path) {
			return fs.SkipDir
		}
		if err == nil {
			err = t.take(cost(path))
		}
		if err == nil {
			err = tooMany(t.fsw.Add(path))
		}
		if err != nil && !errors.Is(err, ErrTooMany) && path != t.root {
			return fs.SkipDir
		}
		return err
	})
}

func (t *tree) take(n int64) error {
	t.count += n
	if inUse.Add(n) > limit() && n > 0 {
		return ErrTooMany
	}
	return nil
}

func tooMany(err error) error {
	for _, full := range []error{syscall.ENOSPC, syscall.EMFILE, syscall.ENFILE} {
		if errors.Is(err, full) {
			return ErrTooMany
		}
	}
	return err
}
