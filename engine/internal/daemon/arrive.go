package daemon

import (
	"context"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (d *Daemon) arrive(ctx context.Context, id core.DeviceID) {
	select {
	case d.arrived <- id:
	case <-ctx.Done():
	}
}
