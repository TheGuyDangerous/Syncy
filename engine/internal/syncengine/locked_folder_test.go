package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestEditStaysAfterTheOtherSideCouldNotReadItsFolder(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("rights cannot be taken away here")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	a, b := newEngine(t), newEngine(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	for engine, dir := range map[*Engine]string{a: dirA, b: dirB} {
		if err := engine.AddFolder(core.Folder{ID: "f", Path: dir}); err != nil {
			t.Fatal(err)
		}
	}
	pull := func() map[string]string {
		stats, err := b.PullFolder(ctx, connectTo(t, ctx, a), "f")
		if err != nil {
			t.Fatal(err)
		}
		return stats.Failed
	}
	sub := filepath.Join(dirA, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, sub, "doc.txt", []byte("v1"))
	pull()
	writeFile(t, dirB, "sub/doc.txt", []byte("edit"))

	t.Cleanup(func() { _ = os.Chmod(sub, 0o755) })
	if err := os.Chmod(sub, 0); err != nil {
		t.Fatal(err)
	}
	if failed := pull(); failed["sub"] == "" {
		t.Fatalf("failed = %v, want sub", failed)
	}
	state := func() activity.Sync {
		folders, _ := b.Folders()
		return b.Activity().Status(folders, []core.Device{{ID: a.ID(), Trusted: true}}).Syncs[0]
	}
	if s := state(); s.State != activity.Failed || !strings.Contains(s.LastError, "sub: ") {
		t.Errorf("state = %+v, want failed with the name of the folder", s)
	}
	if err := os.Chmod(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	pull()
	if s := state(); s.State != activity.UpToDate {
		t.Errorf("state = %+v, want up to date", s)
	}
	assertFile(t, dirB, "sub/doc.txt", []byte("edit"))
	if entries, _ := os.ReadDir(filepath.Join(dirB, "sub")); len(entries) != 1 {
		t.Errorf("sub holds %v, want only doc.txt", entries)
	}
}
