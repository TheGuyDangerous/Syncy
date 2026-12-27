package daemon

import (
	"context"
	"log/slog"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) syncNow(ctx context.Context, folderID string) (unreachable []core.DeviceID) {
	settings, err := d.engine.DiscoverySettings()
	if err != nil {
		slog.Warn("cannot read the discovery settings", "error", err)
	}
	near := &contacts{Daemon: d, settings: settings}
	devices, err := d.store.ListDevices()
	if err != nil {
		slog.Warn("cannot read the device list", "error", err)
	}
	d.tellAbout(ctx, folderID)
	var (
		visits sync.WaitGroup
		mu     sync.Mutex
	)
	unreachable = []core.DeviceID{}
	for _, dev := range devices {
		if dev.ID == d.id.ID() || !dev.Trusted {
			continue
		}
		visits.Go(func() {
			if d.visit(ctx, dev.ID, near.reachableAt(dev), func(conn *transport.Conn) error {
				d.peers.reached(dev.ID)
				return d.pullFolders(ctx, conn, folderID)
			}) {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			unreachable = append(unreachable, dev.ID)
		})
	}
	visits.Wait()
	return unreachable
}

func (d *Daemon) tellAbout(ctx context.Context, only string) {
	folders, _ := d.store.ListFolders()
	for _, f := range folders {
		if only == "" || only == f.ID {
			d.tell(ctx, protocol.FolderChanged{FolderID: f.ID, Now: true})
		}
	}
}
