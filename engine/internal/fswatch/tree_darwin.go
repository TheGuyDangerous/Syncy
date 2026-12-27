package fswatch

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	left     = unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE
	interest = left | unix.NOTE_WRITE | unix.NOTE_LINK
)

type entry struct {
	path   string
	kind   fs.FileMode
	fd     int
	parent *entry
	inside map[string]*entry
}

type tree struct {
	*Watcher
	queue int
	top   *entry
	open  map[int]*entry
}

func (t *tree) watch(e *entry) error {
	fd, err := unix.Open(e.path, unix.O_EVTONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	for err == unix.EINTR {
		fd, err = unix.Open(e.path, unix.O_EVTONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	}
	if err != nil {
		return tooMany(err)
	}
	e.fd, t.open[fd] = fd, e
	if err := take(1); err != nil {
		return err
	}
	if err := t.register(fd, unix.EVFILT_VNODE, interest); err != nil || !e.kind.IsDir() {
		return err
	}
	e.inside = map[string]*entry{}
	return t.list(e)
}

func (t *tree) list(dir *entry) error {
	found, err := os.ReadDir(dir.path)
	if err != nil && (dir == t.top || errors.Is(tooMany(err), ErrTooMany)) {
		return tooMany(err)
	}
	missing := maps.Clone(dir.inside)
	for _, d := range found {
		delete(missing, d.Name())
		if old := dir.inside[d.Name()]; old != nil && (old.fd >= 0 || old.kind == d.Type()) {
			continue
		}
		if err := t.add(dir, d.Name(), d.Type()); err != nil {
			return err
		}
	}
	for _, e := range missing {
		t.drop(e)
	}
	return nil
}

func (t *tree) add(dir *entry, name string, kind fs.FileMode) error {
	e := &entry{path: filepath.Join(dir.path, name), kind: kind, fd: -1, parent: dir}
	if t.ignores(e.path) {
		return nil
	}
	dir.inside[name] = e
	t.signal()
	if !kind.IsRegular() && !kind.IsDir() {
		return nil
	}
	err := t.watch(e)
	if errors.Is(err, fs.ErrNotExist) {
		t.drop(e)
	}
	if !errors.Is(err, ErrTooMany) {
		return nil
	}
	return err
}

func (t *tree) drop(e *entry) {
	t.signal()
	for _, inner := range e.inside {
		t.drop(inner)
	}
	if e.fd >= 0 {
		_ = unix.Close(e.fd)
		_ = take(-1)
		delete(t.open, e.fd)
	}
	if e.parent != nil {
		delete(e.parent.inside, filepath.Base(e.path))
	}
}
