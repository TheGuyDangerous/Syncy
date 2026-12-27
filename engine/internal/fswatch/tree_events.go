//go:build !windows

package fswatch

import (
	"errors"
	"os"

	"github.com/fsnotify/fsnotify"
)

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
