package versioning

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestCutOffCopiesOfEarlierReleasesAreIgnored(t *testing.T) {
	s, root := newStore(t, 2)
	writeAt(t, s.dir, "a~20251231-235959.txt", []byte("whole"), lastYear)
	for _, name := range []string{"a~20251231-235959-1.txt", "a~20251231-235959-2.txt"} {
		writeAt(t, s.dir, name, nil, firstEdit)
	}
	wantTexts(t, s, "a.txt", "whole")
	archiveText(t, s, root, "a.txt", "next", firstEdit)
	wantTexts(t, s, "a.txt", "next", "whole")
	if got := names(t, s.dir); len(got) != 4 {
		t.Errorf("files in the versions folder: %v", got)
	}
}

func TestLeftoversAreIgnoredAndRemovedLater(t *testing.T) {
	s, root := newStore(t, 0)
	old, fresh := fsafe.TempPrefix+"OLD"+fsafe.TempSuffix, fsafe.TempPrefix+"NEW"+fsafe.TempSuffix
	writeAt(t, s.dir, old, []byte("half"), time.Now().Add(-2*leftoverAge))
	writeAt(t, s.dir, fresh, []byte("half"), time.Now())
	archiveText(t, s, root, "a.txt", "whole", firstEdit)
	wantTexts(t, s, "a.txt", "whole")
	if got := names(t, s.dir); len(got) != 2 || got[0] != fresh {
		t.Errorf("files in the versions folder: %v", got)
	}
}

func TestRepeatedTriesSaveOneCopy(t *testing.T) {
	s, root := newStore(t, 3)
	for i, text := range []string{"edit 0", "edit 1", "edit 2"} {
		archiveText(t, s, root, "a.txt", text, firstEdit.Add(time.Duration(i)*time.Second))
	}
	for range 5 {
		if err := s.Archive(root, "a.txt"); err != nil {
			t.Fatalf("Archive: %v", err)
		}
	}
	wantTexts(t, s, "a.txt", texts(2, 0)...)
}

func TestTooLongNameIsReported(t *testing.T) {
	s, root := newStore(t, 0)
	archiveText(t, s, root, "a.txt", "whole", firstEdit)
	rel := strings.Repeat("n", 250)
	writeAt(t, root, rel, []byte("text"), firstEdit)
	done := make(chan error, 1)
	go func() { done <- s.Archive(root, rel) }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("no error for a name that does not fit")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Archive does not end")
	}
	if got := names(t, s.dir); len(got) != 1 {
		t.Errorf("files in the versions folder: %v", got)
	}
}

func TestFileChangedWhileSavingLeavesNoCopy(t *testing.T) {
	_, root := newStore(t, 0)
	src := filepath.Join(root, "a.txt")
	writeAt(t, root, "a.txt", []byte("before"), firstEdit)
	before, err := os.Stat(src)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	writeAt(t, root, "a.txt", []byte("after!"), firstEdit.Add(time.Second))
	if err := saveCopy(src, filepath.Join(root, "copy.txt"), before); !errors.Is(err, errChanged) {
		t.Errorf("got %v, want %v", err, errChanged)
	}
	if got := names(t, root); len(got) != 1 {
		t.Errorf("files in the folder: %v", got)
	}
}
