package syncengine

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
)

func addFolder(t *testing.T, e *Engine, id, dir string) core.Folder {
	t.Helper()
	f := core.Folder{ID: id, Path: dir}
	if err := e.AddFolder(f); err != nil {
		t.Fatal(err)
	}
	return f
}

func swap(t *testing.T, dir, other string) {
	t.Helper()
	for _, move := range [][2]string{{dir, dir + "-away"}, {other, dir}, {dir + "-away", other}} {
		if err := os.Rename(move[0], move[1]); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDriveOfAnotherFolderIsNotTakenForTheRightOne(t *testing.T) {
	e := newEngine(t)
	dir, other := filepath.Join(t.TempDir(), "disk"), filepath.Join(t.TempDir(), "disk")
	for _, d := range []string{dir, other} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f := addFolder(t, e, "photos", dir)
	addFolder(t, e, "music", other)

	swap(t, dir, other)
	if _, err := e.ScanFolder(f); err == nil {
		t.Error("the drive with the music was taken for the photos")
	}
	swap(t, dir, other)
	if _, err := e.ScanFolder(f); err != nil {
		t.Errorf("the right drive is back: %v", err)
	}
}

func TestFolderAddedAgainKeepsItsMark(t *testing.T) {
	e, other, dir := newEngine(t), newEngine(t), t.TempDir()
	f := addFolder(t, e, "f", dir)
	if err := e.RemoveFolder("f"); err != nil {
		t.Fatal(err)
	}
	g := addFolder(t, other, "g", dir)
	addFolder(t, e, "f", dir)
	if err := errors.Join(e.checkMark(f), other.checkMark(g)); err != nil {
		t.Error(err)
	}
}

func TestNothingIsWrittenWhenTheDriveGoesAwayDuringARound(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	addFolder(t, a, "f", dirA)
	addFolder(t, b, "f", dirB)
	writeFile(t, dirA, "new.txt", []byte("text"))
	shared, err := a.FolderSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	conn := connectToSource(t, t.Context(), a, func(id string) (session.Folder, bool) {
		if err := os.RemoveAll(filepath.Join(dirB, fsafe.MarkFile)); err != nil {
			t.Error(err)
		}
		return shared[id], true
	})
	if _, err := b.PullFolder(t.Context(), conn, "f"); !errors.Is(err, session.ErrNotPermitted) {
		t.Errorf("round ended with %v, want ErrNotPermitted", err)
	}
	if entries, _ := os.ReadDir(dirB); len(entries) != 0 {
		t.Errorf("the folder holds %v", entries)
	}
}

func TestReadOnlyFolderIsStillSent(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("rights cannot be taken away here")
	}
	e, dir := newEngine(t), t.TempDir()
	writeFile(t, dir, "photo.jpg", []byte("photo"))
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	f := addFolder(t, e, "f", dir)
	if folder, err := e.ScanFolder(f); err != nil || len(folder.Index.Files) != 1 {
		t.Errorf("folder = %+v, %v, want the photo", folder, err)
	}
}
