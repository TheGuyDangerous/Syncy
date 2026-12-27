package fswatch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func (w *Watcher) expectEnd(t *testing.T) error {
	t.Helper()
	for deadline := time.After(10 * time.Second); ; {
		select {
		case _, ok := <-w.Changed():
			if !ok {
				return w.Close()
			}
		case <-deadline:
			t.Fatal("the watch did not end")
		}
	}
}

func TestCloseEndsTheWatchAndCanBeRepeated(t *testing.T) {
	w := watch(t, t.TempDir())
	for range 2 {
		if err := w.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}
	if err := w.expectEnd(t); err != nil {
		t.Errorf("ended with %v", err)
	}
}

func TestMissingFolderCannotBeWatched(t *testing.T) {
	if _, err := New(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("a missing folder should be an error")
	}
}

func TestWatchEndsWhenTheFolderIsRemoved(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	w := watch(t, dir)
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := w.expectEnd(t); err == nil {
		t.Error("the end should have a reason")
	}
}
