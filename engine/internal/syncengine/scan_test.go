package syncengine

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func writeOld(t *testing.T, dir, name, content string) {
	t.Helper()
	writeFile(t, dir, name, []byte(content))
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
		t.Fatal(err)
	}
}

func (e *Engine) forgeHashes(t *testing.T, f core.Folder) (forged map[string]hashing.Hash) {
	t.Helper()
	files, err := e.store.Files(f)
	if err != nil {
		t.Fatal(err)
	}
	forged = map[string]hashing.Hash{}
	for path, file := range files {
		file.Hash = hashing.OfString("from the list " + path)
		files[path], forged[path] = file, file.Hash
	}
	if err := e.store.SaveFiles(f, files); err != nil {
		t.Fatal(err)
	}
	return forged
}

func TestSecondRoundOverAnUnchangedFolderReadsNothing(t *testing.T) {
	const count = 10_000
	a, b := newEngine(t), newEngine(t)
	folders := map[*Engine]core.Folder{}
	for _, e := range []*Engine{a, b} {
		dir := t.TempDir()
		for i := range count {
			writeOld(t, dir, fmt.Sprintf("%d.txt", i), fmt.Sprint(i))
		}
		folders[e] = addFolder(t, e, "f", dir)
	}
	if stats, err := b.PullFolder(t.Context(), connectTo(t, t.Context(), a), "f"); err != nil || len(stats.Same) != count {
		t.Fatalf("first round: %d files are the same, %v", len(stats.Same), err)
	}
	forged := a.forgeHashes(t, folders[a])
	b.forgeHashes(t, folders[b])
	stats, err := b.PullFolder(t.Context(), connectTo(t, t.Context(), a), "f")
	if err != nil || len(forged) != count || !maps.Equal(stats.Same, forged) || stats.FilesUpdated != 0 {
		t.Errorf("second round: %v, %d known files, %d of them used, %d replaced", err, len(forged), len(stats.Same), stats.FilesUpdated)
	}
}

func TestDeletedFilesLeaveTheListAndUnreadableOnesStay(t *testing.T) {
	e, dir := newEngine(t), t.TempDir()
	for _, name := range []string{"stays.txt", "deleted.txt", "locked.txt"} {
		writeOld(t, dir, name, name)
	}
	f := addFolder(t, e, "f", dir)
	if _, err := e.ScanFolder(f); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "deleted.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "locked.txt"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ScanFolder(f); err != nil {
		t.Fatal(err)
	}
	files, err := e.store.Files(f)
	if _, ok := files["deleted.txt"]; ok || len(files) != 2 || err != nil {
		t.Errorf("known files = %v, %v", files, err)
	}
}

func TestListIsSavedWhileALargeFolderIsRead(t *testing.T) {
	e := newEngine(t)
	f := addFolder(t, e, "f", t.TempDir())
	files := e.knownFiles(f)
	for i := range saveAtMost + 1 {
		files.Remember(fmt.Sprint(i), core.KnownFile{Hash: hashing.OfString("")})
	}
	if saved, err := e.store.Files(f); err != nil || len(saved) != saveAtMost {
		t.Errorf("saved %d files, %v", len(saved), err)
	}
}
