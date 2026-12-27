//go:build !windows

package fswatch

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func limitTo(t *testing.T, n int64) {
	t.Helper()
	old := limit
	limit = func() int64 { return n }
	t.Cleanup(func() { limit = old })
}

func folders(t *testing.T, dir string, count int) {
	t.Helper()
	for i := range count {
		if err := os.MkdirAll(filepath.Join(dir, strconv.Itoa(i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTooManyFoldersAreNotWatched(t *testing.T) {
	limitTo(t, 5)
	dir := t.TempDir()
	folders(t, dir, 9)
	if _, err := New(dir); !errors.Is(err, ErrTooMany) {
		t.Errorf("New = %v, want %v", err, ErrTooMany)
	}
	if used := inUse.Load(); used != 0 {
		t.Errorf("%d places are still in use", used)
	}
}

func TestWatchEndsWhenAFolderGrowsBeyondTheLimit(t *testing.T) {
	limitTo(t, 5)
	dir := t.TempDir()
	w := watch(t, dir)
	folders(t, dir, 9)
	if err := w.expectEnd(t); !errors.Is(err, ErrTooMany) {
		t.Errorf("ended with %v, want %v", err, ErrTooMany)
	}
	if used := inUse.Load(); used != 0 {
		t.Errorf("%d places are still in use", used)
	}
}
