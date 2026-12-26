package daemon

import (
	"context"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/discovery"
)

func (c *contacts) seenNearby(ctx context.Context, p discovery.Peer) {
	dev, err := c.store.GetDevice(core.DeviceID(p.DeviceID))
	if err == nil && c.peers.found(dev.ID, p.Addrs) {
		c.contact(ctx, dev)
	}
}

func (c *contacts) setSearch(ctx context.Context, on bool) {
	switch {
	case on && c.stopSearch == nil:
		searching, stop := context.WithCancel(ctx)
		c.found, c.stopSearch = c.search(searching, string(c.id.ID()), c.listenPort(), c.interval), stop
	case !on && c.stopSearch != nil:
		c.stopSearch()
		for c.found != nil {
			if _, ok := <-c.found; !ok {
				c.found = nil
			}
		}
		c.stopSearch = nil
		c.peers.forgetAddresses()
	}
}
