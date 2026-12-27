package fswatch

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

var (
	ErrTooMany = errors.New("more files and folders than the system can watch")
	errGone    = fmt.Errorf("the folder is not there any more: %w", fs.ErrNotExist)
)

type Watcher struct {
	root    string
	changed chan struct{}
	stop    chan struct{}
	ended   chan struct{}
	once    sync.Once
	err     error
}

func New(dir string) (*Watcher, error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	w := &Watcher{
		root:    root,
		changed: make(chan struct{}, 1),
		stop:    make(chan struct{}),
		ended:   make(chan struct{}),
	}
	run, err := w.open()
	if err != nil {
		return nil, err
	}
	go func() {
		defer close(w.ended)
		defer close(w.changed)
		w.err = run()
	}()
	return w, nil
}

func (w *Watcher) Changed() <-chan struct{} { return w.changed }

func (w *Watcher) Close() error {
	w.once.Do(func() { close(w.stop) })
	<-w.ended
	return w.err
}

func (w *Watcher) signal() {
	select {
	case w.changed <- struct{}{}:
	default:
	}
}

func (w *Watcher) ignores(path string) bool {
	rel, err := filepath.Rel(w.root, path)
	return err != nil || fsafe.Reserved(filepath.ToSlash(rel))
}
