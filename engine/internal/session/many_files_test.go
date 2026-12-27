package session

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func TestPullManyFilesAndOneAddedLater(t *testing.T) {
	const files = 250
	src, dst := t.TempDir(), t.TempDir()
	for i := range files {
		writeFile(t, src, fmt.Sprintf("%03d.txt", i), fmt.Appendf(nil, "file %d", i))
	}
	var index atomic.Pointer[scanner.Index]
	index.Store(scanDir(t, src))
	conn := connectTo(t, func(string) (Folder, bool) {
		return Folder{ID: "f", Dir: src, Index: index.Load()}, true
	})

	stats, err := Pull(testContext(t), conn, "f", dst, scanDir(t, dst))
	if err != nil || stats.FilesUpdated != files || len(stats.Same) != files {
		t.Fatalf("updated %d, same %d, err %v, want %d files", stats.FilesUpdated, len(stats.Same), err, files)
	}
	for i := range files {
		assertSameFile(t, src, dst, fmt.Sprintf("%03d.txt", i))
	}

	writeFile(t, src, "later.txt", []byte("added afterwards"))
	index.Store(scanDir(t, src))
	stats, err = Pull(testContext(t), conn, "f", dst, scanDir(t, dst))
	if err != nil || stats.FilesUpdated != 1 || len(stats.Same) != files+1 {
		t.Fatalf("second round: updated %d, same %d, err %v", stats.FilesUpdated, len(stats.Same), err)
	}
	assertSameFile(t, src, dst, "later.txt")
	assertNoLeftovers(t, dst)
}

func TestIndexWith70000FilesArrives(t *testing.T) {
	const files = 70000
	idx := &scanner.Index{Files: map[string]scanner.FileInfo{}}
	for i := range files {
		path := fmt.Sprintf("photos/2024/a longer album name/picture-%05d.jpg", i)
		idx.Files[path] = entry(path, path)
	}
	conn := connectTo(t, SingleFolder(Folder{ID: "f", Dir: t.TempDir(), Index: idx}))

	got, err := requestIndex(testContext(t), conn, requestTimeout, protocol.FolderSummary{FolderID: "f"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]protocol.FileMeta{}
	for _, f := range got.Files {
		seen[f.Path] = f
	}
	if len(got.Files) != files || len(seen) != files {
		t.Fatalf("%d entries for %d paths, want %d", len(got.Files), len(seen), files)
	}
	for path, fi := range idx.Files {
		if seen[path].Hash != fi.Hash {
			t.Fatalf("wrong hash for %s", path)
		}
	}
}
