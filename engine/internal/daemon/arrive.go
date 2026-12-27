package daemon

import (
	"context"
	"log/slog"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (d *Daemon) arrive(ctx context.Context, id core.DeviceID) {
	select {
	case d.arrived <- id:
	case <-ctx.Done():
	}
}

func (d *Daemon) arriveAll(ctx context.Context) {
	devices, err := d.store.ListDevices()
	if err != nil {
		slog.Warn("cannot read the device list", "error", err)
	}
	for _, dev := range devices {
		d.arrive(ctx, dev.ID)
	}
}
