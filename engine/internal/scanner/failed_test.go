package scanner

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func lock(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("rights cannot be taken away here")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o755) })
}

func TestScanGoesOnAfterUnreadableEntries(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a-locked.txt", []byte("a"))
	writeFile(t, root, "b/deep.txt", []byte("b"))
	writeFile(t, root, "c.txt", []byte("c"))
	before, err := newScanner(t).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	lock(t, filepath.Join(root, "a-locked.txt"))
	lock(t, filepath.Join(root, "b"))

	idx, err := newScanner(t).Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if _, ok := idx.Files["c.txt"]; !ok || len(idx.Files) != 1 {
		t.Errorf("files = %v, want only c.txt", idx.Files)
	}
	for _, path := range []string{"a-locked.txt", "b"} {
		if idx.Failed[path] != "permission denied" {
			t.Errorf("reason for %s = %q, want permission denied", path, idx.Failed[path])
		}
	}
	if changes := Diff(before, idx); len(changes) != 0 {
		t.Errorf("unreadable files were reported as changes: %+v", changes)
	}
}

func TestScanFailsWhenTheFolderItselfCannotBeRead(t *testing.T) {
	root := filepath.Join(t.TempDir(), "folder")
	writeFile(t, root, "a.txt", []byte("a"))
	lock(t, root)
	if idx, err := newScanner(t).Scan(root); err == nil {
		t.Errorf("got %+v without an error", idx)
	}
}

func TestScanReportsLinks(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "folder")
	writeFile(t, root, "a.txt", []byte("a"))
	writeFile(t, dir, "outside/b.txt", []byte("b"))
	if err := os.Symlink(filepath.Join(dir, "outside"), filepath.Join(root, "link")); err != nil {
		t.Skipf("no links here: %v", err)
	}
	if err := os.Symlink(root, filepath.Join(dir, "shortcut")); err != nil {
		t.Fatal(err)
	}
	for _, start := range []string{root, filepath.Join(dir, "shortcut")} {
		idx, err := newScanner(t).Scan(start)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := idx.Files["a.txt"]; !ok || len(idx.Files) != 1 || idx.Skipped["link"] == "" {
			t.Errorf("%s: files %v, skipped %v", start, idx.Files, idx.Skipped)
		}
	}
}
