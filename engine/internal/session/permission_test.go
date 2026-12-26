package session

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func TestPullStopsWhenPermissionEnds(t *testing.T) {
	for _, checks := range []int{0, 1, 2} {
		src, dst := t.TempDir(), t.TempDir()
		writeFile(t, src, "one.bin", deterministicBytes(12*chunker.KiB, 1))
		writeFile(t, src, "two.bin", deterministicBytes(12*chunker.KiB, 2))
		index := scanDir(t, src)

		server, _ := identity.Generate()
		client, _ := identity.Generate()
		ln, err := transport.Listen(server, "127.0.0.1:0", nil)
		if err != nil {
			t.Fatalf("Listen: %v", err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		t.Cleanup(cancel)
		go func() {
			if conn, err := ln.Accept(ctx); err == nil {
				_ = Serve(ctx, conn, SingleFolder(Folder{ID: "f", Dir: src, Index: index}))
			}
		}()
		conn, err := transport.Dial(ctx, client, ln.Addr().String(), nil)
		if err != nil {
			t.Fatalf("Dial: %v", err)
		}
		t.Cleanup(func() { _ = conn.Close() })

		asked := 0
		_, err = Pull(ctx, conn, "f", dst, scanDir(t, dst), WithPermission(func() bool {
			asked++
			return asked <= checks
		}))
		if !errors.Is(err, ErrNotPermitted) {
			t.Errorf("%d checks: Pull = %v, want ErrNotPermitted", checks, err)
		}
		entries, err := os.ReadDir(dst)
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		if len(entries) != checks/2 {
			t.Errorf("%d checks: %d files written, want %d", checks, len(entries), checks/2)
		}
	}
}
