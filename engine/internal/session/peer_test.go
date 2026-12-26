package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func connect(t *testing.T, serve func(context.Context, *transport.Conn)) *transport.Conn {
	t.Helper()
	ctx := testContext(t)
	server, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	client, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := transport.Listen(server, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		if conn, err := ln.Accept(ctx); err == nil {
			serve(ctx, conn)
		}
	}()
	conn, err := transport.Dial(ctx, client, ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func connectTo(t *testing.T, source FolderSource) *transport.Conn {
	t.Helper()
	return connect(t, func(ctx context.Context, conn *transport.Conn) { _ = Serve(ctx, conn, source) })
}

func connectToFrames(t *testing.T, handle func(transport.Stream, protocol.Frame)) *transport.Conn {
	t.Helper()
	return connect(t, func(ctx context.Context, conn *transport.Conn) {
		for {
			s, err := conn.AcceptStream(ctx)
			if err != nil {
				return
			}
			go func() {
				if frame, err := protocol.ReadFrame(s); err == nil {
					handle(s, frame)
				}
			}()
		}
	})
}

func share(t *testing.T, dir string) FolderSource {
	t.Helper()
	return SingleFolder(Folder{ID: "f", Dir: dir, Index: scanDir(t, dir)})
}

func entry(path, content string) scanner.FileInfo {
	hash := hashing.OfString(content)
	return scanner.FileInfo{Path: path, Size: int64(len(content)), Hash: hash,
		Blocks: []chunker.Chunk{{Length: len(content), Hash: hash}}}
}

func assertNoLeftovers(t *testing.T, dir string) {
	t.Helper()
	_ = filepath.WalkDir(dir, func(path string, _ os.DirEntry, _ error) error {
		if strings.HasSuffix(path, fsafe.TempSuffix) {
			t.Errorf("unfinished file left behind: %s", path)
		}
		return nil
	})
}
