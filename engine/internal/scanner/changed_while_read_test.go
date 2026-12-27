package scanner

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func openedBefore(t *testing.T, before string, age time.Duration, after string) (*os.File, os.FileInfo) {
	t.Helper()
	dir := t.TempDir()
	writeDated(t, dir, "a.txt", before, age)
	f, err := os.Open(filepath.Join(dir, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	stat, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "a.txt", []byte(after))
	return f, stat
}

func alwaysOpen(t *testing.T) *Scanner {
	return newScanner(t, WithSettling(NewSettling(Patience{Quiet: time.Hour, Open: time.Hour})))
}

func TestFileThatChangesWhileItIsReadIsNotRemembered(t *testing.T) {
	f, before := openedBefore(t, "old", time.Hour, "changed now")
	known := notes{}
	if fi, err := newScanner(t, WithMemory(known)).readFile(f, "a.txt", before); !errors.Is(err, errUnfinished) || len(known) != 0 {
		t.Errorf("got %+v, %v, remembered %v", fi, err, known)
	}
}

func TestLogThatGrowsWhileItIsReadIsOpenUpToThere(t *testing.T) {
	f, before := openedBefore(t, "line 1\n", 0, "line 1\nline 2\n")
	fi, _, err := alwaysOpen(t).readSettled(f, "a.txt", before)
	if err != nil || fi.Hash != hashing.OfString("line 1\nline 2\n") || fi.Size != 14 {
		t.Errorf("got %+v, %v", fi, err)
	}
}

func TestMixOfOldAndNewIsNeverHandedOut(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "disk.img")
	writeFile(t, dir, "disk.img", make([]byte, 16<<20))
	stop := keepRewriting(t, path)
	defer stop()
	for range 5 {
		idx, err := alwaysOpen(t).Scan(dir)
		if err != nil {
			t.Fatal(err)
		}
		if idx.Waiting["disk.img"] {
			return
		}
	}
	t.Error("a file that was written all the time was handed out in every scan")
}

func keepRewriting(t *testing.T, path string) (stop func()) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		defer f.Close()
		for round := uint64(1); ; round++ {
			for at := int64(0); at < 16<<20; at += 1 << 20 {
				select {
				case <-quit:
					return
				default:
					_, _ = f.WriteAt(binary.BigEndian.AppendUint64(nil, round), at)
				}
			}
		}
	}()
	return func() { close(quit); <-done }
}
