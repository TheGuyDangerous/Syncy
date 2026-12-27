//go:build !windows

package fswatch

import (
	"errors"
	"io/fs"
	"os"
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

func (t *tree) run() error {
	defer t.close()
	for {
		var err error
		select {
		case <-t.stop:
			return nil
		case ev := <-t.fsw.Events:
			err = t.handle(ev)
		case lost := <-t.fsw.Errors:
			if err = tooMany(lost); !errors.Is(err, ErrTooMany) {
				t.signal()
				_ = t.take(-t.count)
				err = t.add(t.root)
			}
		}
		if err != nil {
			return err
		}
	}
}

func (t *tree) handle(ev fsnotify.Event) error {
	if ev.Op == fsnotify.Chmod || t.ignores(ev.Name) {
		return nil
	}
	t.signal()
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		if ev.Name == t.root {
			return errGone
		}
		return t.take(-perEntry)
	}
	if !ev.Has(fsnotify.Create) {
		return nil
	}
	if info, err := os.Lstat(ev.Name); err == nil && info.IsDir() {
		if err := t.add(ev.Name); err != nil {
			return err
		}
	}
	return t.take(perEntry)
}

func tooMany(err error) error {
	for _, full := range []error{syscall.ENOSPC, syscall.EMFILE, syscall.ENFILE} {
		if errors.Is(err, full) {
			return ErrTooMany
		}
	}
	return err
}
