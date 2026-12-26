package session

import (
	"context"
	"errors"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func pullFrom(t *testing.T, serve func(context.Context, *transport.Conn)) error {
	t.Helper()
	server, _ := identity.Generate()
	client, _ := identity.Generate()
	ln, err := transport.Listen(server, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()
	go func() {
		if conn, err := ln.Accept(t.Context()); err == nil {
			serve(t.Context(), conn)
		}
	}()
	conn, err := transport.Dial(t.Context(), client, ln.Addr().String(), nil)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close()
	_, err = Pull(t.Context(), conn, "f", t.TempDir(), &scanner.Index{})
	return err
}

func TestMissingFileListIsNotTakenForARefusal(t *testing.T) {
	err := pullFrom(t, func(ctx context.Context, conn *transport.Conn) {
		if s, err := conn.AcceptStream(ctx); err == nil {
			_ = s.Close()
		}
	})
	if err == nil || errors.Is(err, ErrNotOffered) {
		t.Errorf("err = %v, want a failure that says the list is missing", err)
	}
}

func TestRefusalInTheMiddleIsNamed(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a.txt", []byte("a"))
	folder := Folder{ID: "f", Dir: src, Index: scanDir(t, src)}
	asked := 0
	err := pullFrom(t, func(ctx context.Context, conn *transport.Conn) {
		_ = Serve(ctx, conn, func(string) (Folder, bool) {
			asked++
			return folder, asked == 1
		})
	})
	if !errors.Is(err, ErrNotOffered) {
		t.Errorf("err = %v, want ErrNotOffered", err)
	}
}
