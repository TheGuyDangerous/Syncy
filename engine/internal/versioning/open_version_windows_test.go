package versioning

import (
	"syscall"
	"testing"
)

func TestOpenVersionDoesNotStopTheNextSave(t *testing.T) {
	s, root := newStore(t, 3)
	archiveText(t, s, root, "a.txt", "one", firstEdit)
	archiveText(t, s, root, "a.txt", "two", firstEdit)
	versions, err := s.Versions("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(versions[1].Path)
	if err != nil {
		t.Fatal(err)
	}
	held, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(held)

	archiveText(t, s, root, "a.txt", "one", firstEdit)
	wantTexts(t, s, "a.txt", "one", "two", "one")
}
