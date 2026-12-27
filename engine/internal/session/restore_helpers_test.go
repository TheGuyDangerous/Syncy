package session

import (
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

func newVersions(t *testing.T, rel string, edits ...string) (string, *versioning.Store) {
	t.Helper()
	dir := t.TempDir()
	versions := versioning.New(filepath.Join(dir, fsafe.VersionsDir), 10)
	for _, text := range edits {
		writeFile(t, dir, rel, []byte(text))
		if err := versions.Archive(dir, rel); err != nil {
			t.Fatal(err)
		}
	}
	return dir, versions
}

func stampOf(t *testing.T, versions *versioning.Store, rel, text string) string {
	t.Helper()
	list, err := versions.Versions(rel)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range list {
		if readFileAt(t, v.Path) == text {
			return v.Stamp
		}
	}
	t.Fatalf("no version of %s holds %q", rel, text)
	return ""
}

func wantOneFile(t *testing.T, dir, rel, text string) {
	t.Helper()
	files := scanDir(t, dir).Files
	delete(files, rel)
	for name := range files {
		if !fsafe.Reserved(name) || filepath.Ext(name) == fsafe.TempSuffix {
			t.Errorf("%s is left over", name)
		}
	}
	if got := readFileAt(t, filepath.Join(dir, rel)); got != text {
		t.Errorf("%s = %q, want %q", rel, got, text)
	}
}
