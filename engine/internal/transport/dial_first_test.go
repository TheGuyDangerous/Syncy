package transport

import (
	"net"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
)

func silentAddr(t *testing.T) string {
	t.Helper()
	silent, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenPacket: %v", err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	return silent.LocalAddr().String()
}

func TestDialFirstPassesSilentAddresses(t *testing.T) {
	ctx := testContext(t)
	server, err := identity.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	client, err := identity.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	ln, err := Listen(server, "127.0.0.1:0", nil)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()
	go func() {
		if conn, err := ln.Accept(ctx); err == nil {
			if s, err := conn.AcceptStream(ctx); err == nil {
				_ = s.Close()
			}
		}
	}()

	want := ln.Addr().String()
	addrs := []string{silentAddr(t), "not an address", silentAddr(t), want}
	started := time.Now()
	conn, addr, err := DialFirst(ctx, client, addrs, identity.ExpectPeer(server.ID()))
	if err != nil || addr != want {
		t.Fatalf("DialFirst = %q, %v, want %q", addr, err, want)
	}
	defer conn.Close()
	if took := time.Since(started); took > 4*time.Second {
		t.Errorf("took %s, the silent addresses should not hold it up", took)
	}
	if s, err := conn.OpenStream(ctx); err != nil {
		t.Errorf("the connection should stay usable: %v", err)
	} else if _, err := s.Write([]byte("x")); err != nil {
		t.Errorf("Write: %v", err)
	}
}

func TestDialFirstReportsFailure(t *testing.T) {
	client, err := identity.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, addrs := range [][]string{nil, {"not an address", "neither"}} {
		if conn, _, err := DialFirst(testContext(t), client, addrs, nil); err == nil || conn != nil {
			t.Errorf("DialFirst(%q) should fail", addrs)
		}
	}
}
