package fswatch

import (
	"errors"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

func (w *Watcher) open() (run func() error, err error) {
	path, err := windows.UTF16PtrFromString(w.root)
	if err != nil {
		return nil, err
	}
	dir, err := windows.CreateFile(path, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, err
	}
	r, err := newReader(dir)
	if err != nil {
		_ = windows.CloseHandle(dir)
		return nil, err
	}
	if err := r.start(); err != nil {
		r.close()
		return nil, err
	}
	return func() error { return w.follow(r) }, nil
}

func (w *Watcher) follow(r *reader) error {
	defer r.close()
	quit, idle := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(idle)
		select {
		case <-w.stop:
			_ = windows.SetEvent(r.stop)
		case <-quit:
		}
	}()
	defer func() { close(quit); <-idle }()
	for {
		found, stopped, err := r.wait()
		if stopped {
			return nil
		}
		if err != nil {
			return errors.Join(errGone, err)
		}
		if len(found) == 0 || w.concerns(found) {
			w.signal()
		}
		if err := r.start(); err != nil {
			return errors.Join(errGone, err)
		}
	}
}

func (w *Watcher) concerns(found []byte) bool {
	for {
		entry := (*windows.FileNotifyInformation)(unsafe.Pointer(&found[0]))
		name := unsafe.Slice(&entry.FileName, entry.FileNameLength/2)
		if !w.ignores(filepath.Join(w.root, windows.UTF16ToString(name))) {
			return true
		}
		if entry.NextEntryOffset == 0 {
			return false
		}
		found = found[entry.NextEntryOffset:]
	}
}
