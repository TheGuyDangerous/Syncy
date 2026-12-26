package fsafe

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestLstat(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "a.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("sub", filepath.Join(dir, "link")); err != nil {
		t.Skipf("no links here: %v", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	for rel, want := range map[string]error{
		"sub/a.txt":   nil,
		"sub/b.txt":   fs.ErrNotExist,
		"new/b.txt":   fs.ErrNotExist,
		"link":        ErrLink,
		"link/a.txt":  ErrLink,
		"sub/a.txt/b": ErrNotFolder,
	} {
		if _, err := Lstat(root, rel); !errors.Is(err, want) {
			t.Errorf("Lstat(%q) = %v, want %v", rel, err, want)
		}
	}
}

func TestReasonHidesThePath(t *testing.T) {
	_, err := os.Open(filepath.Join(t.TempDir(), "private", "a.txt"))
	if got, want := Reason(err), errors.Unwrap(err).Error(); got != want {
		t.Errorf("Reason = %q, want %q", got, want)
	}
}
