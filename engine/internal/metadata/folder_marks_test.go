package metadata

import (
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (s *Store) mark(t *testing.T, f core.Folder, mark string) {
	t.Helper()
	if err := s.SetFolderMark(f, mark); err != nil {
		t.Fatal(err)
	}
}

func (s *Store) wantMark(t *testing.T, want string) {
	t.Helper()
	if got, err := s.FolderMark("f"); err != nil || got != want {
		t.Errorf("mark = %q, %v, want %q", got, err, want)
	}
}

func TestMarkStaysUntilTheFolderMoves(t *testing.T) {
	s, folder := storeWithAgreed(t)
	s.wantMark(t, "")
	s.mark(t, folder, "one")
	s.expect(t, "b", agreedOn("old"))
	folder.Paused = true
	if err := s.PutFolder(folder); err != nil {
		t.Fatal(err)
	}
	s.wantMark(t, "one")

	before := folder
	folder.Path = "/elsewhere"
	if err := s.PutFolder(folder); err != nil {
		t.Fatal(err)
	}
	s.mark(t, before, "late")
	s.wantMark(t, "")
}

func TestAgreedIsForgottenWhenTheFolderIsReplaced(t *testing.T) {
	s, folder := storeWithAgreed(t)
	s.mark(t, folder, "one")
	s.mark(t, folder, "one")
	s.expect(t, "b", agreedOn("old"))
	s.mark(t, folder, "two")
	s.expect(t, "b", nil)
	s.expect(t, "c", nil)
}
