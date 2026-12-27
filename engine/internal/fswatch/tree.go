//go:build !windows && !darwin

package fswatch

import (
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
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
	_ = take(-t.count)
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
			t.count++
			err = errors.Join(take(1), tooMany(t.fsw.Add(path)))
		}
		if err != nil && !errors.Is(err, ErrTooMany) && path != t.root {
			return fs.SkipDir
		}
		return err
	})
}
