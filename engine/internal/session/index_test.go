package session

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("line is gone") }

func TestSendIndexReportsAWriteError(t *testing.T) {
	idx := &scanner.Index{Files: map[string]scanner.FileInfo{"a": entry("a", "a")}}
	if err := sendIndex(brokenWriter{}, Folder{ID: "f", Index: idx}); err == nil {
		t.Error("the write error was dropped")
	}
}

func TestSendIndexNamesFilesItCannotDescribe(t *testing.T) {
	huge := scanner.FileInfo{Path: "huge.img", Blocks: make([]chunker.Chunk, protocol.MaxFrameSize/entryBlockSize)}
	idx := &scanner.Index{
		Files:   map[string]scanner.FileInfo{"a": entry("a", "a"), "huge.img": huge},
		Failed:  map[string]string{"locked": "permission denied"},
		Waiting: map[string]bool{"film.mov": true},
	}
	var out bytes.Buffer
	if err := sendIndex(&out, Folder{ID: "f", Index: idx}); err != nil {
		t.Fatal(err)
	}
	frame, err := protocol.ReadFrame(&out)
	if err != nil {
		t.Fatal(err)
	}
	var msg protocol.IndexUpdate
	if err := protocol.Decode(frame, &msg); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(msg.Unsent, " "); len(msg.Files) != 1 || got != "locked huge.img" {
		t.Errorf("files %d, unsent %q", len(msg.Files), got)
	}
	if len(msg.Waiting) != 1 || msg.Waiting[0] != "film.mov" {
		t.Errorf("waiting = %q, want film.mov", msg.Waiting)
	}
}

func TestIncompleteIndexIsAnError(t *testing.T) {
	conn := connectToFrames(t, func(s transport.Stream, _ protocol.Frame) {
		_ = protocol.WriteMessage(s, protocol.TypeIndexUpdate, protocol.IndexUpdate{FolderID: "f"})
		_ = s.Close()
	})
	if _, err := Pull(testContext(t), conn, "f", t.TempDir(), &scanner.Index{}); err == nil {
		t.Error("half a file list counted as a success")
	}
}

func TestFolderThatIsNotOffered(t *testing.T) {
	conn := connectTo(t, share(t, t.TempDir()))
	if _, err := Pull(testContext(t), conn, "other", t.TempDir(), &scanner.Index{}); !errors.Is(err, ErrNotOffered) {
		t.Errorf("err = %v, want ErrNotOffered", err)
	}
}

func TestSlowScanKeepsTheOtherSideInformed(t *testing.T) {
	var out bytes.Buffer
	slow := func(id string) (Folder, bool) {
		time.Sleep(100 * time.Millisecond)
		return Folder{ID: id}, true
	}
	folder, ok, err := awaitFolder(&out, "f", slow, 10*time.Millisecond)
	if err != nil || !ok || folder.ID != "f" {
		t.Fatalf("folder %+v, ok %v, err %v", folder, ok, err)
	}
	frame, err := protocol.ReadFrame(&out)
	if err != nil || frame.Type != protocol.TypeIndexUpdate {
		t.Fatalf("frame %s, err %v", frame.Type, err)
	}
	var msg protocol.IndexUpdate
	if err := protocol.Decode(frame, &msg); err != nil || msg.Final || len(msg.Files) != 0 {
		t.Errorf("message %+v, err %v, want an empty part", msg, err)
	}
}
