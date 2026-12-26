package daemon

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

type device struct {
	*Daemon
	addr string
	dir  string
}

func newPair(t *testing.T, ctx context.Context) (*device, *device) {
	t.Helper()
	a, b := newDevice(t, ctx), newDevice(t, ctx)
	a.trust(t, b, true)
	b.trust(t, a, true)
	a.share(t, core.SendReceive, false)
	b.share(t, core.SendReceive, false)
	return a, b
}

func newDevice(t *testing.T, ctx context.Context) *device {
	t.Helper()
	d, addr := newPeer(t, ctx)
	return &device{Daemon: d, addr: addr, dir: t.TempDir()}
}

func (d *device) trust(t *testing.T, other *device, trusted bool) {
	t.Helper()
	dev := core.Device{ID: other.DeviceID(), Trusted: trusted, Endpoints: []string{other.addr}}
	if err := d.store.PutDevice(dev); err != nil {
		t.Fatalf("PutDevice: %v", err)
	}
}

func (d *device) share(t *testing.T, direction core.SyncDirection, paused bool) {
	t.Helper()
	f := core.Folder{ID: "f", Label: "Folder", Path: d.dir, Direction: direction, Paused: paused}
	if err := d.store.PutFolder(f); err != nil {
		t.Fatalf("PutFolder: %v", err)
	}
}

func (d *device) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(d.dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func (d *device) files(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(d.dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(d.dir, path)
		if strings.HasPrefix(rel, ".syncy-versions") {
			return nil
		}
		data, err := os.ReadFile(path)
		out[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	return out
}

func (d *device) expect(t *testing.T, want map[string]string) {
	t.Helper()
	if got := d.files(t); !maps.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
}
