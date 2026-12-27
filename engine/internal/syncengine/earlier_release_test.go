package syncengine

import (
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
)

func TestFolderOfAnEarlierReleaseIsTakenOverWithoutATransfer(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	addFolder(t, a, "f", dirA)
	f := addFolder(t, b, "f", dirB)
	writeOld(t, dirA, "doc.txt", "first")
	pull := func() session.Stats {
		stats, err := b.PullFolder(t.Context(), connectTo(t, t.Context(), a), "f")
		if err != nil {
			t.Fatal(err)
		}
		return stats
	}
	pull()
	if err := b.store.ForgetFiles(f, []string{"doc.txt"}); err != nil {
		t.Fatal(err)
	}
	if stats := pull(); stats.BlocksFetched+stats.FilesUpdated+stats.Conflicts+len(stats.Agreed) != 0 || len(stats.Same) != 1 {
		t.Errorf("stats = %+v, want nothing new", stats)
	}
	writeOld(t, dirA, "doc.txt", "second")
	if stats := pull(); stats.FilesUpdated != 1 || stats.Conflicts != 0 {
		t.Errorf("stats = %+v, want the edit and no copy", stats)
	}
	assertFile(t, dirB, "doc.txt", []byte("second"))
}
