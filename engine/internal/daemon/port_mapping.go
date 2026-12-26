package daemon

import (
	"context"
	"log/slog"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
)

const (
	natCheckInterval   = time.Minute
	natRefreshInterval = 40 * time.Minute
	natMapTimeout      = 30 * time.Second
)

func (d *Daemon) keepPortMapped(ctx context.Context) {
	var mapping nat.Mapping
	var lastAttempt time.Time
	defer func() { d.unmapPort(mapping) }()
	for {
		settings, err := d.engine.DiscoverySettings()
		internet := err == nil && settings.Internet
		switch {
		case !internet:
			d.unmapPort(mapping)
			mapping, lastAttempt = nat.Mapping{}, time.Time{}
		case lastAttempt.IsZero() || time.Since(lastAttempt) >= natRefreshInterval:
			if fresh, ok := d.refreshMapping(ctx); ok {
				mapping = fresh
			}
			lastAttempt = time.Now()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(natCheckInterval):
		}
	}
}

func (d *Daemon) refreshMapping(ctx context.Context) (nat.Mapping, bool) {
	ctx, cancel := context.WithTimeout(ctx, natMapTimeout)
	defer cancel()
	mapping, err := d.mapPort(ctx, d.listenPort())
	d.setExternal(mapping.Endpoint)
	if err != nil {
		slog.Warn("no router port mapping; this device is reachable from the internet only via a public IP or manual port-forward",
			"error", err)
		return nat.Mapping{}, false
	}
	slog.Info("mapped external endpoint", "endpoint", mapping.Endpoint)
	return mapping, true
}

func (d *Daemon) unmapPort(mapping nat.Mapping) {
	d.setExternal("")
	if mapping.Remove == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), exitLimit)
	defer cancel()
	if err := mapping.Remove(ctx); err != nil {
		slog.Warn("could not remove the router port mapping; it ends by itself within an hour", "error", err)
	}
}
