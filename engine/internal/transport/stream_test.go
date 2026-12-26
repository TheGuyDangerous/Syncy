package transport

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
)

func pair(t *testing.T, ctx context.Context) (client, server *Conn) {
	t.Helper()
	a, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := Listen(a, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	client, err = Dial(ctx, b, ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	server, err = ln.Accept(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return client, server
}

func TestClosedStreamsMakeRoomForNewOnes(t *testing.T) {
	ctx := testContext(t)
	client, server := pair(t, ctx)
	go func() {
		for {
			s, err := server.AcceptStream(ctx)
			if err != nil {
				return
			}
			_, _ = io.ReadFull(s, make([]byte, 1))
			_, _ = s.Write([]byte("answer"))
			_ = s.Close()
		}
	}()
	for i := range 350 {
		s, err := client.OpenStream(ctx)
		if err != nil {
			t.Fatalf("stream %d: %v", i, err)
		}
		_, _ = s.Write([]byte("?"))
		if _, err := io.ReadFull(s, make([]byte, 6)); err != nil {
			t.Fatalf("answer %d: %v", i, err)
		}
		_ = s.Close()
	}
}

func TestTimedStreamGivesUpOnASilentPeer(t *testing.T) {
	const limit = 200 * time.Millisecond
	ctx := testContext(t)
	client, _ := pair(t, ctx)
	s, err := client.OpenStream(ctx)
	if err != nil {
		t.Fatal(err)
	}
	timed := Timed(ctx, s, limit)
	if _, err := timed.Write(make([]byte, 64<<20)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("write that nobody reads: %v", err)
	}
	if _, err := timed.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("read of nothing: %v", err)
	}
	ended, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Timed(ended, s, limit).Read(make([]byte, 1)); !errors.Is(err, context.Canceled) {
		t.Errorf("read after cancel: %v", err)
	}
}
