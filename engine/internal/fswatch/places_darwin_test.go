package fswatch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenamedFoldersAreCountedOnce(t *testing.T) {
	dir := t.TempDir()
	one, other := filepath.Join(dir, "one"), filepath.Join(dir, "other")
	folders(t, one, 20)
	w := watch(t, dir)
	before := inUse.Load()
	for range 3 {
		for _, names := range [][2]string{{one, other}, {other, one}} {
			if err := os.Rename(names[0], names[1]); err != nil {
				t.Fatal(err)
			}
			w.expect(t, "a renamed folder")
		}
	}
	if after := inUse.Load(); after != before {
		t.Errorf("%d places in use after the renames, %d before", after, before)
	}
}

func TestWatchEndsWhenAnInnerFolderGrowsBeyondTheLimit(t *testing.T) {
	limitTo(t, 5)
	dir := t.TempDir()
	folders(t, dir, 1)
	w := watch(t, dir)
	folders(t, filepath.Join(dir, "0"), 9)
	if err := w.expectEnd(t); err != ErrTooMany {
		t.Errorf("ended with %v, want %v", err, ErrTooMany)
	}
}
