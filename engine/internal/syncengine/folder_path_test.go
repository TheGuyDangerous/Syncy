package syncengine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func makeFolders(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
	}
}

func expectRefused(t *testing.T, e *Engine, path, want string) {
	t.Helper()
	err := e.AddFolder(core.Folder{ID: "new", Path: path})
	if err == nil || err.Error() != want {
		t.Errorf("AddFolder(%s) = %v, want %q", path, err, want)
	}
	if _, err := e.GetFolder("new"); err == nil {
		t.Fatalf("%s was added", path)
	}
}

func TestEachWrongPathHasItsOwnMessage(t *testing.T) {
	e, root := newEngine(t), t.TempDir()
	docs := filepath.Join(root, "docs")
	makeFolders(t, filepath.Join(docs, "inner"), filepath.Join(root, "docs2"))
	writeFile(t, root, "plain.txt", []byte("x"))
	if err := e.AddFolder(core.Folder{ID: "docs", Path: docs}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	for path, want := range map[string]string{
		"":                                "this is not the whole path, it has to start at the top of the disk",
		"Documents":                       "this is not the whole path, it has to start at the top of the disk",
		filepath.Join(root, "nope"):       "there is no folder at this path",
		filepath.Join(root, "plain.txt"):  "this path is a file, not a folder",
		docs:                              `this folder is already synced as "docs"`,
		docs + string(filepath.Separator): `this folder is already synced as "docs"`,
		filepath.Join(docs, "inner"):      `this folder is inside "docs", which is already synced`,
		root:                              `this folder contains "docs", which is already synced`,
	} {
		expectRefused(t, e, path, want)
	}
	for id, path := range map[string]string{"docs": docs, "docs2": filepath.Join(root, "docs2")} {
		if err := e.AddFolder(core.Folder{ID: id, Path: path}); err != nil {
			t.Errorf("AddFolder(%s) = %v", path, err)
		}
	}
}

func TestLinksDoNotHideAWrongPath(t *testing.T) {
	e, root := newEngine(t), t.TempDir()
	docs := filepath.Join(root, "docs")
	makeFolders(t, filepath.Join(docs, "inner"))
	link := filepath.Join(root, "link")
	if err := os.Symlink(docs, link); err != nil {
		t.Skipf("no links on this system: %v", err)
	}
	if err := e.AddFolder(core.Folder{ID: "docs", Label: "Docs", Path: docs}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	expectRefused(t, e, link, "this path is a link, choose the folder that it leads to")
	expectRefused(t, e, filepath.Join(link, "inner"), `this folder is inside "Docs", which is already synced`)
}

func TestAMissingFolderStillCountsAsSynced(t *testing.T) {
	e, root := newEngine(t), t.TempDir()
	docs := filepath.Join(root, "drive", "docs")
	makeFolders(t, docs)
	if err := e.AddFolder(core.Folder{ID: "docs", Path: docs}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	if err := os.RemoveAll(docs); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	expectRefused(t, e, filepath.Join(root, "drive"), `this folder contains "docs", which is already synced`)
}

func TestAFolderThatCannotBeReadIsRefused(t *testing.T) {
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if dir, err := os.Open(locked); err == nil {
		_ = dir.Close()
		t.Skip("permissions do not stop this user")
	}
	expectRefused(t, newEngine(t), locked, "this folder cannot be opened: permission denied")
}
