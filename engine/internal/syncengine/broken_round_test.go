package syncengine

import (
	"context"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func TestFilesOfABrokenRoundStayAgreed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	a, b := newEngine(t), newEngine(t)
	dirA, dirB := t.TempDir(), t.TempDir()
	for engine, dir := range map[*Engine]string{a: dirA, b: dirB} {
		if err := engine.AddFolder(core.Folder{ID: "f", Path: dir}); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, dirA, "1.txt", []byte("arrives"))
	writeFile(t, dirA, "2.txt", []byte("does not arrive"))

	ln, err := transport.Listen(a.id, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	shared, err := a.FolderSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if conn, err := ln.Accept(ctx); err == nil {
			serveUntil(ctx, conn, "2.txt", session.Folders(shared))
		}
	}()
	conn, err := transport.Dial(ctx, b.id, ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if stats, _ := b.PullFolder(ctx, conn, "f"); stats.Failed["2.txt"] == "" {
		t.Fatalf("failed = %v, want 2.txt", stats.Failed)
	}

	assertFile(t, dirB, "1.txt", []byte("arrives"))
	agreed, err := b.store.Agreed("f", a.ID())
	if err != nil || len(agreed) != 1 || agreed["1.txt"].TimeHere == 0 {
		t.Errorf("agreed = %v, %v, want 1.txt", agreed, err)
	}
}

func serveUntil(ctx context.Context, conn *transport.Conn, last string, source session.FolderSource) {
	for {
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return
		}
		frame, err := protocol.ReadFrame(s)
		if err != nil {
			return
		}
		var req protocol.BlockRequest
		if protocol.Decode(frame, &req) == nil && req.Path == last {
			_ = conn.Close()
			return
		}
		session.ServeFrame(s, frame, source)
		_ = s.Close()
	}
}
