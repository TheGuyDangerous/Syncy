package session

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func TestPullGoesOnAfterFilesThatFail(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("rights cannot be taken away here")
	}
	src, dst := t.TempDir(), t.TempDir()
	for i := range 20 {
		writeFile(t, src, fmt.Sprintf("%02d.txt", i), fmt.Appendf(nil, "file %d", i))
	}
	writeFile(t, src, "05-locked.txt", []byte("locked"))
	if err := os.Chmod(filepath.Join(src, "05-locked.txt"), 0); err != nil {
		t.Fatal(err)
	}
	tooLong := "07-" + strings.Repeat("x", 300)
	folder := Folder{ID: "f", Dir: src, Index: scanDir(t, src)}
	folder.Index.Files[tooLong] = entry(tooLong, "too long")

	stats, err := Pull(testContext(t), connectTo(t, SingleFolder(folder)), "f", dst, scanDir(t, dst))
	if err != nil {
		t.Fatal(err)
	}
	for i := range 20 {
		assertSameFile(t, src, dst, fmt.Sprintf("%02d.txt", i))
	}
	if len(stats.Failed) != 2 || stats.Failed["05-locked.txt"] == "" || stats.Failed[tooLong] != "file name too long" {
		t.Errorf("failed = %v, want the locked and the too long one", stats.Failed)
	}
	if stats.FilesUpdated != 20 || len(stats.Same) != 20 {
		t.Errorf("updated %d, same %d, want 20", stats.FilesUpdated, len(stats.Same))
	}
	assertNoLeftovers(t, dst)
}

func TestPullGoesOnWhenNamesClash(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "album/pic.txt", []byte("inside a folder"))
	writeFile(t, src, "notes", []byte("a file"))
	writeFile(t, src, "z.txt", []byte("last"))
	writeFile(t, dst, "album", []byte("a file here"))
	writeFile(t, dst, "notes/today.txt", []byte("a folder here"))

	stats := syncDirs(t, src, dst)
	assertSameFile(t, src, dst, "z.txt")
	if len(stats.Failed) != 2 || stats.Failed["album/pic.txt"] == "" || stats.Failed["notes"] == "" {
		t.Errorf("failed = %v", stats.Failed)
	}
	if got := readFileAt(t, filepath.Join(dst, "album")); got != "a file here" {
		t.Errorf("album = %q", got)
	}
}

func TestPullLongNameThatStillFits(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	name := strings.Repeat("n", 250)
	writeFile(t, src, name, []byte("long name"))
	syncDirs(t, src, dst)
	assertSameFile(t, src, dst, name)
}

func TestPullRemovesOldLeftovers(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "a.txt", []byte("a"))
	old, fresh := fsafe.TempPrefix+"OLD"+fsafe.TempSuffix, fsafe.TempPrefix+"NEW"+fsafe.TempSuffix
	writeFile(t, dst, old, []byte("half"))
	writeFile(t, dst, fresh, []byte("half"))
	past := time.Now().Add(-2 * leftoverAge)
	if err := os.Chtimes(filepath.Join(dst, old), past, past); err != nil {
		t.Fatal(err)
	}
	syncDirs(t, src, dst)
	if _, err := os.Stat(filepath.Join(dst, old)); err == nil {
		t.Error("the old unfinished file is still there")
	}
	if _, err := os.Stat(filepath.Join(dst, fresh)); err != nil {
		t.Error("an unfinished file of a running transfer was removed")
	}
}
