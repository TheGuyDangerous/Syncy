package daemon

import (
	"context"
	"log/slog"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/discovery"
)

type contacts struct {
	*Daemon
	settings   core.DiscoverySettings
	found      <-chan discovery.Peer
	stopSearch context.CancelFunc
}

func newContacts(d *Daemon) *contacts {
	return &contacts{Daemon: d, settings: core.DiscoverySettings{Local: true}}
}

func (c *contacts) run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	defer c.setSearch(ctx, false)
	c.contactAll(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case p, ok := <-c.found:
			if !ok {
				c.found = nil
				continue
			}
			c.seenNearby(ctx, p)
		case <-c.engine.DiscoveryChanged():
			c.contactAll(ctx)
		case <-ticker.C:
			c.peers.nextRound()
			c.contactAll(ctx)
		}
	}
}

func (c *contacts) contactAll(ctx context.Context) {
	if settings, err := c.engine.DiscoverySettings(); err == nil {
		c.settings = settings
	}
	c.setSearch(ctx, c.settings.Local)
	devices, err := c.store.ListDevices()
	if err != nil {
		slog.Warn("cannot read the device list; no sync this round", "error", err)
		return
	}
	for _, dev := range devices {
		c.contact(ctx, dev)
	}
}

func (c *contacts) contact(ctx context.Context, dev core.Device) {
	if dev.ID == c.id.ID() || !dev.Trusted && !dev.PendingOutgoing {
		return
	}
	dev.Endpoints = c.reachableAt(dev)
	if len(dev.Endpoints) == 0 || !c.peers.begin(dev.ID) {
		return
	}
	go func() { c.peers.end(dev.ID, c.connect(ctx, dev)) }()
}

func (c *contacts) connect(ctx context.Context, dev core.Device) bool {
	if dev.Trusted {
		return c.syncWithAddr(ctx, dev.ID, dev.Endpoints...)
	}
	return c.engine.SendFriendRequest(ctx, dev)
}
