package metadata

import (
	"reflect"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func someFiles() map[string]core.KnownFile {
	return map[string]core.KnownFile{
		"empty.txt": {Modified: 1, Hash: hashing.OfString(""), Blocks: []chunker.Chunk{}},
		"sub/film.mov": {
			Size: 5_000_007, Modified: 1_700_000_000_123_456_789, Changed: -2, Hash: hashing.OfString("film"),
			Blocks: []chunker.Chunk{
				{Length: 5_000_000, Hash: hashing.OfString("1")},
				{Offset: 5_000_000, Length: 7, Hash: hashing.OfString("2")},
			},
		},
	}
}

func storeWithFiles(t *testing.T) (*Store, core.Folder) {
	t.Helper()
	s, folder := newTestStore(t), core.Folder{ID: "f", Path: "/photos"}
	if err := s.PutFolder(folder); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFolderMark(folder, "first"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveFiles(folder, someFiles()); err != nil {
		t.Fatal(err)
	}
	s.expectFiles(t, folder, someFiles())
	return s, folder
}

func (s *Store) expectFiles(t *testing.T, folder core.Folder, want map[string]core.KnownFile) {
	t.Helper()
	if want == nil {
		want = map[string]core.KnownFile{}
	}
	if got, err := s.Files(folder); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("files = %+v, %v, want %+v", got, err, want)
	}
}

func TestFileWithDamagedPartsIsNotKnown(t *testing.T) {
	s, folder := storeWithFiles(t)
	empty := map[string]core.KnownFile{"empty.txt": someFiles()["empty.txt"]}
	s.exec(t, `UPDATE files SET size = size + 1 WHERE path = 'sub/film.mov'`)
	s.expectFiles(t, folder, empty)
	s.exec(t, `UPDATE files SET blocks = X'00' WHERE path = 'sub/film.mov'`)
	s.expectFiles(t, folder, empty)
}

func TestFilesAreForgotten(t *testing.T) {
	elsewhere := core.Folder{ID: "f", Path: "/elsewhere"}
	for name, change := range map[string]func(*Store, core.Folder) error{
		"one by one": func(s *Store, f core.Folder) error {
			return s.ForgetFiles(f, []string{"empty.txt", "sub/film.mov"})
		},
		"folder moved":    func(s *Store, _ core.Folder) error { return s.PutFolder(elsewhere) },
		"folder removed":  func(s *Store, _ core.Folder) error { return s.RemoveFolder("f") },
		"folder replaced": func(s *Store, f core.Folder) error { return s.SetFolderMark(f, "second") },
	} {
		t.Run(name, func(t *testing.T) {
			s, folder := storeWithFiles(t)
			if err := change(s, folder); err != nil {
				t.Fatal(err)
			}
			s.expectFiles(t, folder, nil)
			s.expectFiles(t, elsewhere, nil)
		})
	}
}

func TestLateListOfAMovedFolderIsNotSaved(t *testing.T) {
	s, folder := storeWithFiles(t)
	moved := core.Folder{ID: "f", Path: "/elsewhere"}
	if err := s.PutFolder(moved); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveFiles(folder, someFiles()); err != nil {
		t.Fatal(err)
	}
	s.expectFiles(t, moved, nil)
}
