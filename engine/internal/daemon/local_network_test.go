package daemon

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/discovery"
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const testInterval = 200 * time.Millisecond

type localNetwork struct {
	mu   sync.Mutex
	here map[string]string
}

func (n *localNetwork) set(id, addr string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.here[id] = addr; addr == "" {
		delete(n.here, id)
	}
}

func (n *localNetwork) others(id string) (peers []discovery.Peer) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for other, addr := range n.here {
		if other != id {
			peers = append(peers, discovery.Peer{DeviceID: other, Addrs: []string{addr}})
		}
	}
	return peers
}

func (n *localNetwork) watch(ctx context.Context, id string, port int, every time.Duration) <-chan discovery.Peer {
	found := make(chan discovery.Peer)
	go func() {
		defer close(found)
		n.set(id, nat.Endpoint("127.0.0.1", port))
		defer n.set(id, "")
		for ctx.Err() == nil {
			for _, p := range n.others(id) {
				select {
				case found <- p:
				case <-ctx.Done():
				}
			}
			select {
			case <-ctx.Done():
			case <-time.After(every):
			}
		}
	}()
	return found
}

func (n *localNetwork) start(t *testing.T, dataDir string, setUp ...func(*Daemon)) (d *folderDevice, stop func()) {
	t.Helper()
	daemon, err := New(testConfig(dataDir))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	daemon.interval, daemon.search = testInterval, n.watch
	daemon.engine.SetPatience(scanner.Patience{})
	daemon.mapPort = func(context.Context, int) (nat.Mapping, error) { return nat.Mapping{}, errors.New("no router") }
	for _, set := range setUp {
		set(daemon)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = daemon.Run(ctx)
	}()
	stop = sync.OnceFunc(func() {
		cancel()
		<-done
		_ = daemon.Close()
	})
	t.Cleanup(stop)
	return &folderDevice{Daemon: daemon, dir: t.TempDir()}, stop
}

func (n *localNetwork) startPair(t *testing.T, setUp ...func(*Daemon)) (a, b *folderDevice, stopB func()) {
	t.Helper()
	a, _ = n.start(t, t.TempDir(), setUp...)
	b, stopB = n.start(t, t.TempDir(), setUp...)
	for d, other := range map[*folderDevice]*folderDevice{a: b, b: a} {
		d.share(t, core.SendReceive, false)
		if err := d.store.PutDevice(core.Device{ID: other.DeviceID(), Trusted: true}); err != nil {
			t.Fatalf("PutDevice: %v", err)
		}
	}
	return a, b, stopB
}
