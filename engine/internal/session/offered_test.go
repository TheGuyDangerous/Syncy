package session

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func askBlock(ctx context.Context, conn *transport.Conn, path string, ref protocol.BlockRef) (data []byte, err error) {
	req := protocol.BlockRequest{FolderID: "f", Path: path, Blocks: []protocol.BlockRef{ref}}
	err = requestBlocks(ctx, conn, requestTimeout, req, func(_ protocol.BlockRef, got []byte) error {
		data = got
		return nil
	})
	return data, err
}

func TestOnlyOfferedBlocksAreSent(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))
	folder := Folder{ID: "f", Dir: src, Index: scanDir(t, src)}
	for _, rel := range []string{".syncy-versions/a.txt", ".syncy-1.syncy-tmp", "unlisted.txt"} {
		writeFile(t, src, rel, []byte("hello"))
	}
	folder.Index.Files[".syncy-versions/a.txt"] = entry(".syncy-versions/a.txt", "hello")
	ctx, conn, hash := testContext(t), connectTo(t, SingleFolder(folder)), hashing.OfString("hello")

	for _, ref := range []protocol.BlockRef{
		{Length: -1, Hash: hash}, {Length: math.MaxInt, Hash: hash}, {Length: 6, Hash: hash},
		{Offset: -1, Length: 5, Hash: hash}, {Offset: math.MaxInt64, Length: 5, Hash: hash}, {Offset: 1, Length: 4, Hash: hashing.OfString("ello")},
	} {
		if data, err := askBlock(ctx, conn, "a.txt", ref); err == nil {
			t.Errorf("%+v was answered with %q", ref, data)
		}
	}
	good := protocol.BlockRef{Length: 5, Hash: hash}
	for _, rel := range []string{".syncy-versions/a.txt", ".syncy-1.syncy-tmp", "unlisted.txt", "../a.txt", ""} {
		if data, err := askBlock(ctx, conn, rel, good); err == nil {
			t.Errorf("%q was answered with %q", rel, data)
		}
	}
	if data, err := askBlock(ctx, conn, "a.txt", good); err != nil || string(data) != "hello" {
		t.Errorf("a good request after the bad ones gave %q, err %v", data, err)
	}
}

func TestFilesBehindLinksAreNotSent(t *testing.T) {
	src, outside := t.TempDir(), t.TempDir()
	writeFile(t, src, "sub/a.txt", []byte("hello"))
	writeFile(t, outside, "a.txt", []byte("hello"))
	source := share(t, src)
	if err := os.RemoveAll(filepath.Join(src, "sub")); err != nil {
		t.Fatal(err)
	}
	link(t, outside, filepath.Join(src, "sub"))
	ref := protocol.BlockRef{Length: 5, Hash: hashing.OfString("hello")}
	if data, err := askBlock(testContext(t), connectTo(t, source), "sub/a.txt", ref); err == nil {
		t.Errorf("answered with %q", data)
	}
}

func TestAFaultStaysInsideItsRequest(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("hello"))
	good := share(t, src)
	conn := connectTo(t, func(id string) (Folder, bool) {
		if id == "broken" {
			return Folder{ID: id, Dir: src}, true
		}
		return good(id)
	})
	ctx := testContext(t)
	if _, err := requestIndex(ctx, conn, requestTimeout, protocol.FolderSummary{FolderID: "broken"}); err == nil {
		t.Error("the broken folder was answered")
	}
	if index, err := requestIndex(ctx, conn, requestTimeout, protocol.FolderSummary{FolderID: "f"}); err != nil || len(index.Files) != 1 {
		t.Errorf("the next request gave %+v, err %v", index, err)
	}
}
