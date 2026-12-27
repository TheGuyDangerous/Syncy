package session

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRestoreCanBeUndone(t *testing.T) {
	const rel = "docs/plan.md"
	dir, versions := newVersions(t, rel, "first", "second")
	writeFile(t, dir, rel, []byte("never saved"))
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(dir, rel), old, old); err != nil {
		t.Fatal(err)
	}

	kept, err := Restore(dir, versions, rel, stampOf(t, versions, rel, "first"))
	if err != nil {
		t.Fatal(err)
	}
	wantOneFile(t, dir, rel, "first")
	if info, _ := os.Stat(filepath.Join(dir, rel)); time.Since(info.ModTime()) > time.Minute {
		t.Errorf("the restored file is from %v, other devices would take it for an old one", info.ModTime())
	}
	if kept != stampOf(t, versions, rel, "never saved") {
		t.Errorf("kept = %q, want the content before", kept)
	}
	if _, err := Restore(dir, versions, rel, kept); err != nil {
		t.Fatal(err)
	}
	wantOneFile(t, dir, rel, "never saved")
}

func TestRestoreBringsAMissingFileBack(t *testing.T) {
	const rel = "docs/deep/plan.md"
	dir, versions := newVersions(t, rel, "first")
	if err := os.RemoveAll(filepath.Join(dir, "docs")); err != nil {
		t.Fatal(err)
	}
	if kept, err := Restore(dir, versions, rel, stampOf(t, versions, rel, "first")); err != nil || kept != "" {
		t.Fatalf("kept %q, %v", kept, err)
	}
	wantOneFile(t, dir, rel, "first")
}

func TestRestoringBackAndForthLosesNoVersion(t *testing.T) {
	const rel = "a.txt"
	var edits []string
	for i := range 10 {
		edits = append(edits, fmt.Sprintf("edit %d", i))
	}
	dir, versions := newVersions(t, rel, edits...)
	for range 3 {
		for _, text := range []string{"edit 0", "edit 0", "edit 9"} {
			if _, err := Restore(dir, versions, rel, stampOf(t, versions, rel, text)); err != nil {
				t.Fatal(err)
			}
			wantOneFile(t, dir, rel, text)
		}
	}
	for _, text := range edits {
		stampOf(t, versions, rel, text)
	}

	writeFile(t, dir, rel, []byte("never saved"))
	if _, err := Restore(dir, versions, rel, stampOf(t, versions, rel, "edit 1")); err != nil {
		t.Fatal(err)
	}
	wantOneFile(t, dir, rel, "edit 1")
	stampOf(t, versions, rel, "never saved")
}

func TestRestoreKeepsTheRights(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no such rights here")
	}
	dir, versions := newVersions(t, "run.sh", "first", "second")
	path := filepath.Join(dir, "run.sh")
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(dir, versions, "run.sh", stampOf(t, versions, "run.sh", "first")); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o700 {
		t.Errorf("rights = %v, want 0700", info.Mode().Perm())
	}
}
