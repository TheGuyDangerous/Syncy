package embedded

import (
	"context"
	"crypto/x509"
	"net"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func ask(t *testing.T, conn *transport.Conn) {
	t.Helper()
	s, err := conn.OpenStream(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := protocol.WriteMessage(s, protocol.TypeFolderListRequest, struct{}{}); err != nil {
		t.Fatal(err)
	}
	if _, err := protocol.ReadFrame(s); err != nil {
		t.Fatal(err)
	}
}

func TestStartWithAnotherNameTakesThePortOverFromOpenConnections(t *testing.T) {
	options := testOptions(t)
	free, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	options.ListenAddr = free.LocalAddr().String()
	_ = free.Close()
	if _, err := Start(options); err != nil {
		t.Fatal(err)
	}
	id, err := identity.Generate()
	if err != nil {
		t.Fatal(err)
	}
	anyone := func(core.DeviceID, *x509.Certificate) error { return nil }
	conn, err := transport.Dial(t.Context(), id, options.ListenAddr, anyone)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ask(t, conn)

	options.DeviceName = "Renamed"
	api, err := Start(options)
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Port struct {
			Open  bool
			Error string
		} `json:"sync_port"`
	}
	get(t, api, "secret", "/status", &status)
	if !status.Port.Open {
		t.Errorf("the sync port is closed after the new start: %s", status.Port.Error)
	}
	wait, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, _ = conn.AcceptStream(wait); !conn.Lost() {
		t.Error("the other device was not told that the connection ended")
	}
}
