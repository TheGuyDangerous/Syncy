package daemon

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) syncWithAddr(ctx context.Context, peer core.DeviceID, addrs ...string) bool {
	return d.visit(ctx, peer, addrs, func(conn *transport.Conn) error { return d.pullFolders(ctx, conn, "") })
}

func (d *Daemon) visit(ctx context.Context, peer core.DeviceID, addrs []string, sync func(*transport.Conn) error) bool {
	if !d.trusted(peer) {
		return false
	}
	conn, addr, err := transport.DialFirst(ctx, d.id, addrs, identity.ExpectPeer(peer))
	if err != nil {
		d.engine.Activity().DeviceFailed(peer, fmt.Errorf("cannot reach the device: %w", err))
		return false
	}
	defer conn.Close()
	defer d.keepSeen(ctx, peer)()
	d.engine.ExchangeAddresses(ctx, conn, addr)
	if err := sync(conn); err != nil {
		d.engine.Activity().DeviceFailed(peer, err)
		return false
	}
	return true
}

func (d *Daemon) pullFolders(ctx context.Context, conn *transport.Conn, only string) error {
	folders, err := d.store.ListFolders()
	for _, f := range folders {
		if f.Receives() && (only == "" || only == f.ID) {
			d.pull(ctx, conn, f.ID, d.engine.PullFolder)
		}
	}
	return err
}

func (d *Daemon) takes(folderID string) bool {
	f, err := d.store.GetFolder(folderID)
	return err == nil && f.Receives()
}

type pullFunc func(context.Context, *transport.Conn, string) (session.Stats, error)

func (d *Daemon) pull(ctx context.Context, conn *transport.Conn, folderID string, pull pullFunc) {
	lock, _ := d.pulling.LoadOrStore(folderID, new(sync.Mutex))
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	if !d.trusted(conn.Peer()) {
		return
	}
	if stats, _ := pull(ctx, conn, folderID); stats.FilesUpdated > 0 {
		d.tell(ctx, protocol.FolderChanged{FolderID: folderID})
	}
}

func (d *Daemon) keepSeen(ctx context.Context, peer core.DeviceID) (disconnected func()) {
	d.engine.MarkSeen(peer)
	ctx, disconnected = context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(d.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				d.engine.MarkSeen(peer)
			}
		}
	}()
	return disconnected
}
