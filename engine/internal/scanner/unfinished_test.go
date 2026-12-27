package scanner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func settlingScanner(t *testing.T) *Scanner {
	return newScanner(t, WithSettling(NewSettling(Patience{Quiet: 300 * time.Millisecond, Rest: time.Second, Hold: time.Hour})))
}

func TestSavedFileIsInTheSameScan(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.txt", []byte("saved once"))
	started := time.Now()
	idx, err := settlingScanner(t).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := idx.Files["a.txt"]; !ok || len(idx.Waiting) != 0 {
		t.Errorf("files %v, waiting %v", idx.Files, idx.Waiting)
	}
	if took := time.Since(started); idx.Worked <= 0 || idx.Worked > took-100*time.Millisecond {
		t.Errorf("worked for %s in %s, want the pause left out", idx.Worked, took)
	}
}

func TestFileThatChangesDuringTheScanWaits(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "rests.txt", []byte("done"))
	writeFile(t, root, "film.mov", []byte("0"))
	stop := keepWriting(t, filepath.Join(root, "film.mov"))
	s := settlingScanner(t)
	for range 2 {
		idx, err := s.Scan(root)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := idx.Files["film.mov"]; ok || !idx.Waiting["film.mov"] || !idx.Unknown("film.mov") || len(idx.Files) != 1 {
			t.Errorf("files %v, waiting %v", idx.Files, idx.Waiting)
		}
	}
	stop()
	var idx *Index
	for range 2 {
		time.Sleep(time.Second)
		var err error
		if idx, err = s.Scan(root); err != nil {
			t.Fatal(err)
		}
	}
	if len(idx.Files) != 2 || len(idx.Waiting) != 0 {
		t.Errorf("after the end: files %v, waiting %v", idx.Files, idx.Waiting)
	}
}

func TestFileThatChangesWhileItIsReadWaits(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.txt", []byte("old"))
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(root, "a.txt"), old, old); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	before, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "a.txt", []byte("changed now"))
	if fi, _, err := settlingScanner(t).readSettled(f, "a.txt", before); !errors.Is(err, errUnfinished) {
		t.Errorf("got %+v, %v", fi, err)
	}
}

func keepWriting(t *testing.T, path string) (stop func()) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		defer f.Close()
		for {
			select {
			case <-quit:
				return
			case <-time.After(10 * time.Millisecond):
				_, _ = f.WriteString("more")
			}
		}
	}()
	return func() { close(quit); <-done }
}
