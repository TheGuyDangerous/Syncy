package daemon

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const (
	sharedFolder    = "shared"
	pullTimeout     = time.Minute
	connectAttempts = 5
)

type device struct {
	*Daemon
	name string
	addr string
	dir  string
}

func waitsFor(t *testing.T, issue int) {
	t.Helper()
	if os.Getenv("SYNCY_OPEN_ISSUES") == "" {
		t.Skipf("waits for issue #%d; set SYNCY_OPEN_ISSUES=1 to run it anyway", issue)
	}
}

func startDevices(t *testing.T, count int) []*device {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	devices := make([]*device, count)
	for i := range devices {
		d, addr := newPeer(t, ctx)
		devices[i] = &device{Daemon: d, name: string(rune('a' + i)), addr: addr, dir: t.TempDir()}
		devices[i].setFolder(t, core.SendReceive, false)
	}
	for _, d := range devices {
		for _, other := range devices {
			if d != other {
				d.trust(t, other)
			}
		}
	}
	return devices
}

func (d *device) trust(t *testing.T, other *device) {
	t.Helper()
	err := d.engine.AddDevice(core.Device{
		ID:        other.DeviceID(),
		Trusted:   true,
		Endpoints: []string{other.addr},
	})
	if err != nil {
		t.Fatalf("AddDevice: %v", err)
	}
}

func (d *device) setFolder(t *testing.T, direction core.SyncDirection, paused bool) {
	t.Helper()
	err := d.engine.AddFolder(core.Folder{
		ID:        sharedFolder,
		Path:      d.dir,
		Direction: direction,
		Paused:    paused,
	})
	if err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
}

func (d *device) pull(t *testing.T, from *device) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	for range connectAttempts {
		if d.syncWithAddr(ctx, from.DeviceID(), from.addr) {
			return
		}
	}
	t.Fatalf("device %s could not connect to device %s", d.name, from.name)
}

func exchange(t *testing.T, first, second *device) {
	t.Helper()
	second.pull(t, first)
	first.pull(t, second)
}
