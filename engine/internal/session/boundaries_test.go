package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("no links here: %v", err)
	}
}

func TestIncomingPathsStayInTheFolder(t *testing.T) {
	src, dst, outside := t.TempDir(), t.TempDir(), t.TempDir()
	writeFile(t, src, "link/new.txt", []byte("new"))
	writeFile(t, src, "single", []byte("new"))
	writeFile(t, src, "ok.txt", []byte("new"))
	writeFile(t, outside, "old.txt", []byte("old"))
	link(t, outside, filepath.Join(dst, "link"))
	link(t, filepath.Join(outside, "old.txt"), filepath.Join(dst, "single"))
	folder := Folder{ID: "f", Dir: src, Index: scanDir(t, src)}
	bad := []string{"../up.txt", ".syncy-versions/v.txt", ".SYNCY-VERSIONS/v.txt", "a/../.syncy-versions/v.txt", "x.syncy-tmp"}
	for _, path := range bad {
		folder.Index.Files[path] = entry(path, "new")
	}

	stats, err := Pull(testContext(t), connectTo(t, SingleFolder(folder)), "f", dst, scanDir(t, dst))
	if err != nil {
		t.Fatal(err)
	}
	assertSameFile(t, src, dst, "ok.txt")
	for _, path := range append(bad, "link/new.txt", "single") {
		if stats.Failed[path] == "" {
			t.Errorf("%s was not reported", path)
		}
	}
	if stats.Skipped["link"] == "" || stats.Skipped["single"] == "" {
		t.Errorf("skipped = %v, want both links", stats.Skipped)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 1 || readFileAt(t, filepath.Join(outside, "old.txt")) != "old" {
		t.Errorf("files outside the folder changed: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(dst, ".syncy-versions")); err == nil {
		t.Error("the versions folder was written to")
	}
}

func TestPullRefusesAWrongBlockList(t *testing.T) {
	good := entry("a.txt", "hello")
	shifted, short, negative := good, good, good
	shifted.Blocks = append(good.Blocks[:0:0], good.Blocks...)
	shifted.Blocks[0].Offset = 1 << 40
	short.Size = 4
	negative.Blocks = append(good.Blocks[:0:0], good.Blocks...)
	negative.Blocks[0].Length = -5
	for _, fi := range []scanner.FileInfo{shifted, short, negative} {
		if validBlocks(fileMeta(fi)) {
			t.Errorf("%+v was accepted", fi)
		}
	}
	if !validBlocks(fileMeta(good)) || !validBlocks(protocol.FileMeta{}) {
		t.Error("a right block list was refused")
	}
}
