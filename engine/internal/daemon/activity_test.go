package daemon

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func statusOf(t *testing.T, d *Daemon) activity.Status {
	t.Helper()
	folders, err := d.engine.Folders()
	if err != nil {
		t.Fatalf("Folders: %v", err)
	}
	devices, err := d.engine.Devices()
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	return d.engine.Activity().Status(folders, devices)
}

func trustingPair(t *testing.T, ctx context.Context) (*Daemon, *Daemon, string) {
	t.Helper()
	a, _ := newPeer(t, ctx)
	b, addrB := newPeer(t, ctx)
	for d, other := range map[*Daemon]*Daemon{a: b, b: a} {
		if err := d.engine.AddDevice(core.Device{ID: other.DeviceID(), Trusted: true}); err != nil {
			t.Fatalf("AddDevice: %v", err)
		}
	}
	return a, b, addrB
}

func addFolder(t *testing.T, d *Daemon, path string) {
	t.Helper()
	if err := d.engine.AddFolder(core.Folder{ID: "docs", Path: path}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
}

func TestStatusNamesFolderDeviceAndTimeAfterSync(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a, b, addrB := trustingPair(t, ctx)
	addFolder(t, a, t.TempDir())

	a.syncWithAddr(ctx, b.DeviceID(), addrB)
	if s := statusOf(t, a).Syncs[0]; s.State != activity.Idle || s.LastError == "" {
		t.Fatalf("the other device lacks the folder, status = %+v, want idle with a reason", s)
	}

	shared := t.TempDir()
	if err := os.WriteFile(filepath.Join(shared, "a.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	addFolder(t, b, shared)
	a.syncWithAddr(ctx, b.DeviceID(), addrB)
	status := statusOf(t, a)
	s := status.Syncs[0]
	if s.FolderID != "docs" || s.DeviceID != b.DeviceID() || s.State != activity.UpToDate || time.Since(s.LastSuccess) > time.Minute {
		t.Fatalf("status = %+v, want docs up to date with B just now", s)
	}
	if status.Peers[0].LastSeen.IsZero() {
		t.Error("B should count as seen")
	}
	if seen := statusOf(t, b).Peers[0]; seen.LastSeen.IsZero() {
		t.Error("A should count as seen on B")
	}
}

func TestUnreadableFolderShowsAsFailedOnBothSides(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a, b, addrB := trustingPair(t, ctx)
	gone := filepath.Join(t.TempDir(), "gone")
	addFolder(t, a, gone)
	addFolder(t, b, gone)

	a.syncWithAddr(ctx, b.DeviceID(), addrB)
	requestFolderList(t, ctx, a, b, addrB)
	for _, d := range []*Daemon{a, b} {
		s := statusOf(t, d).Syncs[0]
		if s.State != activity.Failed || !strings.Contains(s.LastError, "cannot read the folder") || !strings.Contains(s.LastError, gone) {
			t.Errorf("status = %+v, want failed with the path", s)
		}
	}
}

func TestUnreachableDeviceKeepsTheReason(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a, b, _ := trustingPair(t, ctx)
	if a.syncWithAddr(ctx, b.DeviceID(), "not-an-address") {
		t.Fatal("a sync with a wrong address should fail")
	}
	if peer := statusOf(t, a).Peers[0]; !strings.Contains(peer.LastError, "cannot reach the device") {
		t.Errorf("peer = %+v, want the reason", peer)
	}
}
