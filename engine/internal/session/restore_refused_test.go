package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

func TestUnknownVersionChangesNothing(t *testing.T) {
	dir, versions := newVersions(t, "a.txt", "first")
	writeFile(t, dir, "a.txt", []byte("current"))
	stamp := stampOf(t, versions, "a.txt", "first")
	for _, c := range []struct {
		rel, stamp string
		want       error
	}{
		{"a.txt", "20200101-000000-01", versioning.ErrNoVersion},
		{"a.txt", "", versioning.ErrNoVersion},
		{"b.txt", stamp, versioning.ErrNoVersion},
		{"../a.txt", stamp, fsafe.ErrUnsafePath},
		{"", stamp, fsafe.ErrUnsafePath},
		{"./a.txt", stamp, fsafe.ErrUnsafePath},
		{fsafe.VersionsDir + "/a.txt", stamp, fsafe.ErrUnsafePath},
	} {
		if _, err := Restore(dir, versions, c.rel, c.stamp); !errors.Is(err, c.want) {
			t.Errorf("%q at %q: %v, want %v", c.rel, c.stamp, err, c.want)
		}
	}
	wantOneFile(t, dir, "a.txt", "current")
	if list, _ := versions.Versions("a.txt"); len(list) != 1 {
		t.Errorf("%d versions, want 1", len(list))
	}
}

func TestRestoreLeavesFoldersAndLinksAlone(t *testing.T) {
	dir, versions := newVersions(t, "a.txt", "first")
	stamp, path := stampOf(t, versions, "a.txt", "first"), filepath.Join(dir, "a.txt")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(dir, versions, "a.txt", stamp); !errors.Is(err, errNotFile) {
		t.Errorf("folder: %v, want %v", err, errNotFile)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "target.txt", []byte("of the link"))
	if err := os.Symlink("target.txt", path); err != nil {
		t.Skipf("no links here: %v", err)
	}
	if _, err := Restore(dir, versions, "a.txt", stamp); !errors.Is(err, fsafe.ErrLink) {
		t.Errorf("link: %v, want %v", err, fsafe.ErrLink)
	}
	if got := readFileAt(t, filepath.Join(dir, "target.txt")); got != "of the link" {
		t.Errorf("target of the link = %q", got)
	}
}

func TestRestoreIntoAMissingFolderFails(t *testing.T) {
	dir, versions := newVersions(t, "a.txt", "first")
	stamp := stampOf(t, versions, "a.txt", "first")
	away := filepath.Join(dir, "away")
	if _, err := Restore(away, versions, "a.txt", stamp); err == nil {
		t.Error("no error for a folder that is not there")
	}
	if _, err := os.Stat(away); err == nil {
		t.Error("the missing folder was made")
	}
}
