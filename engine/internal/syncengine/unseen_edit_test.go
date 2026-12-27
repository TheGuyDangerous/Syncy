package syncengine

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
)

func (e *Engine) editUnseen(t *testing.T, f core.Folder, name, content string) {
	t.Helper()
	before, err := e.store.Files(f)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(f.Path, name)
	writeFile(t, f.Path, name, []byte(content))
	date := time.Unix(0, before[name].Modified)
	if err := os.Chtimes(path, date, date); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ScanFolder(f); err != nil {
		t.Fatal(err)
	}
	after, err := e.store.Files(f)
	if err != nil {
		t.Fatal(err)
	}
	old := before[name]
	old.Changed = after[name].Changed
	if err := e.store.SaveFiles(f, map[string]core.KnownFile{name: old}); err != nil {
		t.Fatal(err)
	}
}

func TestEditThatTheDiskDoesNotShowIsNeverReplaced(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	addFolder(t, a, "f", t.TempDir())
	here := addFolder(t, b, "f", t.TempDir())
	there, _ := a.GetFolder("f")
	pull := func() session.Stats {
		stats, err := b.PullFolder(t.Context(), connectTo(t, t.Context(), a), "f")
		if err != nil {
			t.Fatal(err)
		}
		return stats
	}
	writeOld(t, there.Path, "doc.txt", "first")
	pull()
	writeOld(t, here.Path, "doc.txt", "first")
	pull()
	b.editUnseen(t, here, "doc.txt", "typed")
	writeOld(t, there.Path, "doc.txt", "from the other device")

	if stats := pull(); stats.FilesUpdated != 0 || stats.Failed["doc.txt"] == "" {
		t.Errorf("stats = %+v, want the file left alone", stats)
	}
	assertFile(t, here.Path, "doc.txt", []byte("typed"))
	if stats := pull(); stats.Conflicts != 1 {
		t.Errorf("stats = %+v, want both versions", stats)
	}
	assertFile(t, here.Path, "doc.txt", []byte("typed"))
}

func TestEditThatTheDiskDoesNotShowIsSentWhenItIsAskedFor(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	there := addFolder(t, a, "f", t.TempDir())
	here := addFolder(t, b, "f", t.TempDir())
	writeOld(t, there.Path, "doc.txt", "first")
	if _, err := a.ScanFolder(there); err != nil {
		t.Fatal(err)
	}
	a.editUnseen(t, there, "doc.txt", "typed")
	for range 2 {
		if _, err := b.PullFolder(t.Context(), connectTo(t, t.Context(), a), "f"); err != nil {
			t.Fatal(err)
		}
	}
	assertFile(t, here.Path, "doc.txt", []byte("typed"))
}
