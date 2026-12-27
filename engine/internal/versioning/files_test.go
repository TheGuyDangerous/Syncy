package versioning

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func TestFilesNamesEveryFileOnce(t *testing.T) {
	want := []string{
		".notes", ".notes~old", "docs/deep/notes.tar.gz", "docs/notes.txt", "notes",
		"notes.txt", "notes.txt~", "notes.txt~20260101-120000", "notes~", "notes~old.txt",
	}
	s, root := newStore(t, 3)
	for _, rel := range want {
		archiveEdits(t, s, root, rel, 2)
	}
	writeAt(t, s.dir, "notes~mine", []byte("mine"), firstEdit)
	writeAt(t, s.dir, "cut~20251231-235959.txt", []byte("cut off"), firstEdit)
	writeAt(t, s.dir, fsafe.TempPrefix+"NEW"+fsafe.TempSuffix, []byte("half"), firstEdit)

	files, err := s.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	var got []string
	for _, f := range files {
		got = append(got, f.Path)
		if f.Versions != 2 {
			t.Errorf("%s has %d versions, want 2", f.Path, f.Versions)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("files = %q, want %q", got, want)
	}
}

func TestFilesOfAFolderWithoutVersions(t *testing.T) {
	s, _ := newStore(t, 0)
	if files, err := s.Files(); err != nil || files == nil || len(files) != 0 {
		t.Errorf("files = %#v, %v, want an empty list", files, err)
	}
}

func TestOpenTakesOnlyListedStamps(t *testing.T) {
	s, root := newStore(t, 0)
	archiveText(t, s, root, "a.txt", "saved", firstEdit)
	archiveText(t, s, root, "b.txt", "other file", firstEdit)
	writeAt(t, s.dir, "a~mine.txt", []byte("not a version"), firstEdit)
	writeAt(t, s.dir, "a~20251231-235959.txt", []byte("cut off"), firstEdit)
	writeAt(t, s.dir, "a~x/y.txt", nil, firstEdit)

	versions, _ := s.Versions("a.txt")
	f, err := s.Open("a.txt", versions[0].Stamp)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer f.Close()
	if text, _ := io.ReadAll(f); string(text) != "saved" {
		t.Errorf("opened %q", text)
	}
	other, _ := s.Versions("b.txt")
	for _, stamp := range []string{
		"", "mine", "20251231-235959", "20200101-000000-01", versions[0].Stamp + "0",
		"x/../../b", "x/../b~" + other[0].Stamp, " " + versions[0].Stamp,
	} {
		if f, err := s.Open("a.txt", stamp); !errors.Is(err, ErrNoVersion) {
			f.Close()
			t.Errorf("stamp %q: %v, want ErrNoVersion", stamp, err)
		}
	}
}

func TestLinkIsNotAVersion(t *testing.T) {
	s, root := newStore(t, 0)
	archiveText(t, s, root, "a.txt", "saved", firstEdit)
	if err := os.Symlink(filepath.Join(root, "a.txt"), filepath.Join(s.dir, "a~20260101-000000-01.txt")); err != nil {
		t.Skipf("no links here: %v", err)
	}
	wantTexts(t, s, "a.txt", "saved")
}

func TestContentSavedBeforeMovesToTheTop(t *testing.T) {
	s, root := newStore(t, 3)
	for i, text := range []string{"one", "two", "three", "one", "three", "one"} {
		archiveText(t, s, root, "a.txt", text, firstEdit.AddDate(0, 0, i))
	}
	wantTexts(t, s, "a.txt", "one", "three", "two")
	if versions, _ := s.Versions("a.txt"); !versions[0].ModTime.Equal(firstEdit) {
		t.Errorf("the date of the copy changed to %v", versions[0].ModTime)
	}
}
