package daemon

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

type folderDevice struct {
	*Daemon
	addr string
	dir  string
}

func newFolderPair(t *testing.T, ctx context.Context) (*folderDevice, *folderDevice) {
	t.Helper()
	a, b := newFolderDevice(t, ctx), newFolderDevice(t, ctx)
	a.trust(t, b, true)
	b.trust(t, a, true)
	a.share(t, core.SendReceive, false)
	b.share(t, core.SendReceive, false)
	return a, b
}

func newFolderDevice(t *testing.T, ctx context.Context) *folderDevice {
	t.Helper()
	d, addr := newPeer(t, ctx)
	return &folderDevice{Daemon: d, addr: addr, dir: t.TempDir()}
}

func (d *folderDevice) trust(t *testing.T, other *folderDevice, trusted bool) {
	t.Helper()
	dev := core.Device{ID: other.DeviceID(), Trusted: trusted, Endpoints: []string{other.addr}}
	if err := d.store.PutDevice(dev); err != nil {
		t.Fatalf("PutDevice: %v", err)
	}
}

func (d *folderDevice) share(t *testing.T, direction core.SyncDirection, paused bool) {
	t.Helper()
	f := core.Folder{ID: "f", Label: "Folder", Path: d.dir, Direction: direction, Paused: paused}
	if err := d.engine.AddFolder(f); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
}

func (d *folderDevice) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(d.dir, name), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func (d *folderDevice) files(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(d.dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(d.dir, path)
		if fsafe.Reserved(filepath.ToSlash(rel)) {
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

func (d *folderDevice) expect(t *testing.T, want map[string]string) {
	t.Helper()
	if got := d.files(t); !maps.Equal(got, want) {
		t.Fatalf("files = %v, want %v", got, want)
	}
}
