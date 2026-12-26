package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/discovery"
)

func TestLocalNetworkSwitchDoesNotWaitForTheNextRound(t *testing.T) {
	ctx := testContext(t)
	d, _ := newPeer(t, ctx)
	d.interval = time.Hour
	searching := make(chan bool, 1)
	d.search = func(ctx context.Context, _ string, _ int, _ time.Duration) <-chan discovery.Peer {
		searching <- true
		found := make(chan discovery.Peer)
		context.AfterFunc(ctx, func() {
			searching <- false
			close(found)
		})
		return found
	}
	go (&contacts{Daemon: d}).run(ctx)

	for _, on := range []bool{true, false, true} {
		if err := d.engine.SetDiscoverySettings(core.DiscoverySettings{Local: on}); err != nil {
			t.Fatalf("SetDiscoverySettings: %v", err)
		}
		select {
		case got := <-searching:
			if got != on {
				t.Fatalf("searching = %v, want %v", got, on)
			}
		case <-time.After(patience):
			t.Fatalf("switching to %v had no effect", on)
		}
	}
}

func TestConnectionFromADeviceEndsThePause(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.peers.begin(b.DeviceID())
	a.peers.end(b.DeviceID(), false)
	if a.peers.begin(b.DeviceID()) {
		t.Fatal("a failure should be followed by a pause")
	}
	b.syncFrom(t, ctx, a)
	if !a.peers.begin(b.DeviceID()) {
		t.Error("a device that just connected should be contacted without a pause")
	}
}
