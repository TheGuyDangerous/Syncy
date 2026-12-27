package fswatch

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func watch(t *testing.T, dir string) *Watcher {
	t.Helper()
	w, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func (w *Watcher) expect(t *testing.T, what string) {
	t.Helper()
	select {
	case _, ok := <-w.Changed():
		if !ok {
			t.Fatalf("%s ended the watch: %v", what, w.Close())
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("%s was not noticed", what)
	}
	w.quiet()
}

func (w *Watcher) quiet() (noticed bool) {
	for {
		select {
		case _, ok := <-w.Changed():
			if noticed = true; !ok {
				return noticed
			}
		case <-time.After(300 * time.Millisecond):
			return noticed
		}
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEveryKindOfChangeIsNoticed(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "old.txt"), "old")
	w := watch(t, dir)
	file, sub := filepath.Join(dir, "new.txt"), filepath.Join(dir, "sub")
	steps := []struct {
		what string
		do   func() error
	}{
		{"an edit", func() error { return os.WriteFile(filepath.Join(dir, "old.txt"), []byte("edited"), 0o644) }},
		{"a new file", func() error { return os.WriteFile(file, []byte("new"), 0o644) }},
		{"a file put in its place", func() error { return os.Rename(filepath.Join(dir, "old.txt"), file) }},
		{"an edit after that", func() error { return os.WriteFile(file, []byte("once more"), 0o644) }},
		{"a new folder", func() error { return os.MkdirAll(filepath.Join(sub, "deep"), 0o755) }},
		{"a file in it", func() error { return os.WriteFile(filepath.Join(sub, "deep", "in.txt"), []byte("x"), 0o644) }},
		{"a renamed folder", func() error { return os.Rename(sub, filepath.Join(dir, "other")) }},
		{"a file in the renamed folder", func() error {
			return os.WriteFile(filepath.Join(dir, "other", "deep", "in.txt"), []byte("xy"), 0o644)
		}},
		{"the old name for a new folder", func() error { return os.MkdirAll(filepath.Join(sub, "deep"), 0o755) }},
		{"the old name for a new file", func() error { return os.WriteFile(filepath.Join(sub, "deep", "in.txt"), []byte("y"), 0o644) }},
		{"an edit of the new file", func() error { return os.WriteFile(filepath.Join(sub, "deep", "in.txt"), []byte("yx"), 0o644) }},
		{"a removed file", func() error { return os.Remove(file) }},
	}
	for _, step := range steps {
		if err := step.do(); err != nil {
			t.Fatalf("%s: %v", step.what, err)
		}
		w.expect(t, step.what)
	}
}

func TestFilesOfSyncyAreNotAChange(t *testing.T) {
	dir := t.TempDir()
	kept := filepath.Join(dir, fsafe.VersionsDir)
	if err := os.Mkdir(kept, 0o755); err != nil {
		t.Fatal(err)
	}
	w := watch(t, dir)
	write(t, filepath.Join(kept, "old.txt"), "kept")
	write(t, filepath.Join(dir, fsafe.MarkFile), "mark")
	write(t, filepath.Join(dir, fsafe.TempPrefix+"x"+fsafe.TempSuffix), "half")
	if w.quiet() {
		t.Error("the files of Syncy itself were taken for a change")
	}
}
