package daemon

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) syncWithAddr(ctx context.Context, peer core.DeviceID, addrs ...string) bool {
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

	folders, err := d.store.ListFolders()
	if err != nil {
		d.engine.Activity().DeviceFailed(peer, err)
		return false
	}
	for _, f := range folders {
		if f.Receives() {
			d.pull(ctx, conn, f.ID)
		}
	}
	return true
}

func (d *Daemon) pull(ctx context.Context, conn *transport.Conn, folderID string) {
	lock, _ := d.pulling.LoadOrStore(folderID, new(sync.Mutex))
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	if d.trusted(conn.Peer()) {
		_, _ = d.engine.PullFolder(ctx, conn, folderID)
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
