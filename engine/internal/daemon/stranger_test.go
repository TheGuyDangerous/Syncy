package daemon

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func TestStrangerWhoSaysNothingIsDisconnected(t *testing.T) {
	ctx := testContext(t)
	b := newFolderDevice(t, ctx)
	d, err := New(testConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	d.strangerLimit = 200 * time.Millisecond
	a := &folderDevice{Daemon: d, addr: startPeer(t, ctx, d)}

	conn := b.connect(t, ctx, a)
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := conn.AcceptStream(wait); err == nil || wait.Err() != nil {
		t.Fatal("a stranger who opens no stream should be disconnected after the limit")
	}
}

func TestFriendRequestsHaveALimit(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderDevice(t, ctx), newFolderDevice(t, ctx)
	for i := range metadata.MaxFriendRequests {
		id := core.DeviceID(fmt.Sprintf("stranger-%d", i))
		if err := a.engine.RecordFriendRequest(id, "", nil); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	if err := a.engine.RecordFriendRequest("stranger-0", "again", nil); err != nil {
		t.Errorf("a waiting device should be able to ask again: %v", err)
	}

	request := protocol.FriendRequest{FromID: string(b.DeviceID())}
	send := func(conn *transport.Conn) protocol.MessageType {
		return answer(t, ask(t, ctx, conn, protocol.TypeFriendRequest, request)).Type
	}
	if got := send(b.connect(t, ctx, a)); got != protocol.TypeError {
		t.Errorf("request over the limit answered with %s, want %s", got, protocol.TypeError)
	}
	if err := a.engine.RejectFriendRequest("stranger-0"); err != nil {
		t.Fatalf("RejectFriendRequest: %v", err)
	}
	if got := send(b.connect(t, ctx, a)); got != protocol.TypeAck {
		t.Errorf("request with a free place answered with %s, want %s", got, protocol.TypeAck)
	}
}
