package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestEditStaysWhenItsConflictCopyCannotBeStored(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	a, b := newEngine(t), newEngine(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	for engine, dir := range map[*Engine]string{a: dirA, b: dirB} {
		if err := engine.AddFolder(core.Folder{ID: "f", Path: dir}); err != nil {
			t.Fatal(err)
		}
	}
	name := strings.Repeat("n", 230)
	writeFile(t, dirA, name, []byte("v1"))
	runSync(t, ctx, a.id, b.id, a, b, "f")
	assertFile(t, dirB, name, []byte("v1"))

	writeFile(t, dirA, name, []byte("edit-from-A"))
	writeFile(t, dirB, name, []byte("edit-from-B"))
	writeFile(t, dirA, "other.txt", []byte("goes on"))
	for range 3 {
		conn := connectTo(t, ctx, a)
		stats, err := b.PullFolder(ctx, conn, "f")
		if err != nil || stats.Failed[name] == "" {
			t.Fatalf("failed = %v, err %v", stats.Failed, err)
		}
		assertFile(t, dirB, name, []byte("edit-from-B"))
	}
	assertFile(t, dirB, "other.txt", []byte("goes on"))
	if entries, _ := os.ReadDir(filepath.Join(dirB, ".syncy-versions")); len(entries) != 0 {
		t.Errorf("unexpected versions: %v", entries)
	}
}
