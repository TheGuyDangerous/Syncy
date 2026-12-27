package fswatch

import (
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func (w *Watcher) open() (run func() error, err error) {
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, tooMany(err)
	}
	unix.CloseOnExec(queue)
	t := &tree{Watcher: w, queue: queue, top: &entry{path: w.root, kind: fs.ModeDir, fd: -1}, open: map[int]*entry{}}
	err = t.register(0, unix.EVFILT_USER, 0)
	if err == nil {
		err = t.watch(t.top)
	}
	if err != nil {
		t.close()
		return nil, err
	}
	select {
	case <-w.changed:
	default:
	}
	return t.run, nil
}

func (t *tree) register(id, filter int, notes uint32) error {
	change := make([]unix.Kevent_t, 1)
	unix.SetKevent(&change[0], id, filter, unix.EV_ADD|unix.EV_CLEAR)
	change[0].Fflags = notes
	_, err := unix.Kevent(t.queue, change, nil, nil)
	return err
}

func (t *tree) close() {
	t.drop(t.top)
	_ = unix.Close(t.queue)
}

func (t *tree) run() error {
	quit, idle := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(idle)
		select {
		case <-t.stop:
			_ = t.register(0, unix.EVFILT_USER, unix.NOTE_TRIGGER)
		case <-quit:
		}
	}()
	defer t.close()
	defer func() { close(quit); <-idle }()
	found := make([]unix.Kevent_t, 1)
	for {
		_, err := unix.Kevent(t.queue, nil, found, nil)
		if err == unix.EINTR {
			continue
		}
		if err != nil || found[0].Filter == unix.EVFILT_USER {
			return err
		}
		if e := t.open[int(found[0].Ident)]; e != nil {
			err = t.handle(e, found[0].Fflags)
		}
		if err != nil {
			return err
		}
	}
}

func (t *tree) handle(e *entry, notes uint32) error {
	isDir := e.kind.IsDir()
	if notes&left != 0 || !isDir && notes&unix.NOTE_LINK != 0 {
		if e == t.top {
			return errGone
		}
		t.drop(e)
		info, err := os.Lstat(e.path)
		if err != nil {
			return nil
		}
		return t.add(e.parent, filepath.Base(e.path), info.Mode().Type())
	}
	if !isDir {
		t.signal()
		return nil
	}
	return t.list(e)
}
