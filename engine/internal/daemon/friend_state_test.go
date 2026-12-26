package daemon

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
)

func (d *folderDevice) friend(t *testing.T, other *folderDevice) core.Device {
	t.Helper()
	dev, err := d.store.GetDevice(other.DeviceID())
	if err != nil {
		t.Fatalf("GetDevice: %v", err)
	}
	return dev
}

func TestLastSeenFollowsTheConnection(t *testing.T) {
	a, b, _ := (&localNetwork{here: map[string]string{}}).startPair(t)
	for range 3 {
		now := time.Now().Truncate(time.Second)
		eventually(t, "last seen on both sides", func() bool {
			return !a.friend(t, b).LastSeen.Before(now) && !b.friend(t, a).LastSeen.Before(now)
		})
		time.Sleep(time.Second)
	}
}

func TestLastSeenMovesOnWhileAConnectionStaysOpen(t *testing.T) {
	ctx := testContext(t)
	daemon, err := New(testConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = daemon.Close() })
	daemon.interval = testInterval
	a, b := &folderDevice{Daemon: daemon, addr: startPeer(t, ctx, daemon)}, newFolderDevice(t, ctx)
	a.trust(t, b, true)
	b.connect(t, ctx, a)
	time.Sleep(1500 * time.Millisecond)
	now := time.Now().Truncate(time.Second)
	eventually(t, "last seen", func() bool { return !a.friend(t, b).LastSeen.Before(now) })
}

func TestConnectionRefreshesSavedAddressesOnBothSides(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	const old = "192.0.2.7:22067"
	saved := core.Device{ID: a.DeviceID(), Trusted: true, Name: "my laptop", Endpoints: []string{old}}
	if err := b.store.PutDevice(saved); err != nil {
		t.Fatalf("PutDevice: %v", err)
	}
	a.syncFrom(t, ctx, b)
	got := b.friend(t, a)
	if want := []string{a.addr, old}; !slices.Equal(got.Endpoints, want) || got.Name != "my laptop" {
		t.Errorf("saved friend = %+v, want addresses %q and the same name", got, want)
	}
	if got := a.friend(t, b).Endpoints; !slices.Equal(got, []string{b.addr}) {
		t.Errorf("addresses of b = %q, want %q", got, b.addr)
	}
}

func TestPortMappingIsRemovedOnExit(t *testing.T) {
	d, err := New(testConfig(t.TempDir()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer d.Close()
	if err := d.engine.SetDiscoverySettings(core.DiscoverySettings{Internet: true}); err != nil {
		t.Fatalf("SetDiscoverySettings: %v", err)
	}
	ctx, exit := context.WithCancel(context.Background())
	removed := false
	d.mapPort = func(context.Context, int) (nat.Mapping, error) {
		exit()
		return nat.Mapping{Endpoint: "203.0.113.5:1", Remove: func(context.Context) error {
			removed = true
			return nil
		}}, nil
	}
	if err := d.Run(ctx); err != nil || !removed {
		t.Errorf("Run = %v, mapping removed = %v", err, removed)
	}
}
