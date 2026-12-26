package syncengine

import (
	"context"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func connectTo(t *testing.T, ctx context.Context, e *Engine) *transport.Conn {
	t.Helper()
	ln, err := transport.Listen(e.id, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	folders, err := e.FolderSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if conn, err := ln.Accept(ctx); err == nil {
			_ = session.Serve(ctx, conn, session.Folders(folders))
		}
	}()
	client, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := transport.Dial(ctx, client, ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}
