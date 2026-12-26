package syncengine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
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
	if err := os.Chmod(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	pull()
	assertFile(t, dirB, "sub/doc.txt", []byte("edit"))
	if entries, _ := os.ReadDir(filepath.Join(dirB, "sub")); len(entries) != 1 {
		t.Errorf("sub holds %v, want only doc.txt", entries)
	}
}
