package daemon

import (
	"context"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *folderDevice) connect(t *testing.T, ctx context.Context, to *folderDevice) *transport.Conn {
	t.Helper()
	conn, err := transport.Dial(ctx, d.id, to.addr, identity.ExpectPeer(to.DeviceID()))
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func ask(t *testing.T, ctx context.Context, conn *transport.Conn, typ protocol.MessageType, msg any) transport.Stream {
	t.Helper()
	s, err := conn.OpenStream(ctx)
	if err != nil {
		t.Fatalf("OpenStream: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := protocol.WriteMessage(s, typ, msg); err != nil {
		t.Fatalf("WriteMessage: %v", err)
	}
	return s
}

func answer(t *testing.T, s transport.Stream) protocol.Frame {
	t.Helper()
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		t.Fatalf("ReadFrame: %v", err)
	}
	return frame
}

func TestEveryRequestIsCheckedOnAnOpenConnection(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.write(t, "doc.txt", "original")
	conn := b.connect(t, ctx, a)

	index, err := a.engine.ScanFolder(core.Folder{ID: "f", Path: a.dir})
	if err != nil {
		t.Fatalf("ScanFolder: %v", err)
	}
	block := index.Index.Files["doc.txt"].Blocks[0]
	blocks := protocol.BlockRequest{FolderID: "f", Path: "doc.txt", Blocks: []protocol.BlockRef{
		{Offset: block.Offset, Length: block.Length, Hash: block.Hash},
	}}
	check := func(name string, wantIndex, wantBlocks protocol.MessageType, wantFolders string) {
		t.Helper()
		if got := answer(t, ask(t, ctx, conn, protocol.TypeFolderSummary, protocol.FolderSummary{FolderID: "f"})); got.Type != wantIndex {
			t.Errorf("%s: index request answered with %s, want %s", name, got.Type, wantIndex)
		}
		if got := answer(t, ask(t, ctx, conn, protocol.TypeBlockRequest, blocks)); got.Type != wantBlocks {
			t.Errorf("%s: block request answered with %s, want %s", name, got.Type, wantBlocks)
		}
		if got := answer(t, ask(t, ctx, conn, protocol.TypeFolderListRequest, nil)); string(got.Payload) != wantFolders {
			t.Errorf("%s: folder list = %s, want %s", name, got.Payload, wantFolders)
		}
	}
	shared, none := `{"folders":[{"id":"f","label":"Folder"}]}`, `{"folders":[]}`
	refused := protocol.TypeError

	check("two way", protocol.TypeIndexUpdate, protocol.TypeBlockData, shared)
	a.share(t, core.SendReceive, true)
	check("paused", refused, refused, none)
	a.share(t, core.ReceiveOnly, false)
	check("receive only", refused, refused, none)
	a.share(t, core.SendOnly, false)
	check("send only", protocol.TypeIndexUpdate, protocol.TypeBlockData, shared)

	if got := answer(t, ask(t, ctx, conn, protocol.TypeFolderSummary, protocol.FolderSummary{FolderID: "other"})); got.Type != refused {
		t.Errorf("unknown folder answered with %s, want %s", got.Type, refused)
	}
	a.trust(t, b, false)
	untrusted := `{"code":"untrusted","message":"this device is not trusted; only friend requests are accepted"}`
	check("removed friend", refused, refused, untrusted)
}
