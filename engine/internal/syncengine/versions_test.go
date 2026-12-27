package syncengine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func TestNothingIsRestoredIntoAReplacedFolder(t *testing.T) {
	e, dir := newEngine(t), t.TempDir()
	f := addFolder(t, e, "f", dir)
	writeFile(t, dir, "a.txt", []byte("first"))
	if err := versionsOf(f).Archive(dir, "a.txt"); err != nil {
		t.Fatal(err)
	}
	versions, err := e.FolderVersions("f", "a.txt")
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions = %+v, %v", versions, err)
	}
	writeFile(t, dir, "a.txt", []byte("of another drive"))
	if err := os.Remove(filepath.Join(dir, fsafe.MarkFile)); err != nil {
		t.Fatal(err)
	}

	if _, err := e.FilesWithVersions("f"); err == nil {
		t.Error("the files of a replaced folder are listed")
	}
	if _, err := e.RestoreVersion("f", "a.txt", versions[0].Stamp); err == nil {
		t.Error("no error for a replaced folder")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(got) != "of another drive" {
		t.Errorf("a.txt = %q", got)
	}
	if err := e.ConfirmFolder("f"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.RestoreVersion("f", "a.txt", versions[0].Stamp); err != nil {
		t.Errorf("after the folder was confirmed: %v", err)
	}
}
