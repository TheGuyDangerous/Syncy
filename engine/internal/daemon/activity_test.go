package daemon

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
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

func TestStatusNamesFolderDeviceAndTimeAfterSync(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	b.setFolder(t, core.SendReceive, true)
	a.pull(t, b)
	if s := statusOf(t, a.Daemon).Syncs[0]; s.State != activity.Idle || s.LastError == "" {
		t.Fatalf("B's folder is paused, status = %+v, want idle with a reason", s)
	}

	b.setFolder(t, core.SendReceive, false)
	a.pull(t, b)
	status := statusOf(t, a.Daemon)
	s := status.Syncs[0]
	if s.FolderID != sharedFolder || s.DeviceID != b.DeviceID() || s.State != activity.UpToDate || time.Since(s.LastSuccess) > time.Minute {
		t.Fatalf("status = %+v, want the folder up to date with B just now", s)
	}
	if status.Peers[0].LastSeen.IsZero() || statusOf(t, b.Daemon).Peers[0].LastSeen.IsZero() {
		t.Error("both devices should have seen each other")
	}

	a.setFolder(t, core.SendReceive, false)
	if s := statusOf(t, a.Daemon).Syncs[0]; s.State != activity.Idle || !s.LastSuccess.IsZero() {
		t.Errorf("after the folder was changed = %+v, want nothing left of the last round", s)
	}
}

func TestUnreadableFolderShowsAsFailedOnBothSides(t *testing.T) {
	devices := startDevices(t, 2)
	reader, owner := devices[0], devices[1]
	owner.dir = filepath.Join(t.TempDir(), "gone")
	owner.setFolder(t, core.SendReceive, false)
	for _, round := range []struct{ puller, from *device }{{reader, owner}, {owner, reader}} {
		round.puller.pull(t, round.from)
		s := statusOf(t, owner.Daemon).Syncs[0]
		if s.State != activity.Failed || !strings.Contains(s.LastError, "cannot read the folder") || !strings.Contains(s.LastError, owner.dir) {
			t.Errorf("%s pulled, status = %+v, want failed with the path", round.puller.name, s)
		}
		owner.engine.Activity().ForgetFolder(sharedFolder)
	}
}

func TestUnreachableDeviceKeepsTheReason(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	if a.syncWithAddr(t.Context(), b.DeviceID(), "not-an-address") {
		t.Fatal("a sync with a wrong address should fail")
	}
	if peer := statusOf(t, a.Daemon).Peers[0]; !strings.Contains(peer.LastError, "cannot reach the device") {
		t.Errorf("peer = %+v, want the reason", peer)
	}
}

func TestLostConnectionIsNamedInPlainWords(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	conn, err := transport.Dial(t.Context(), a.id, b.addr, identity.ExpectPeer(b.DeviceID()))
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	conn.Close()
	_, _ = a.engine.PullFolder(t.Context(), conn, sharedFolder)
	if s := statusOf(t, a.Daemon).Syncs[0]; s.State != activity.Failed || !strings.Contains(s.LastError, "lost the connection to the device") {
		t.Errorf("status = %+v, want failed with the lost connection", s)
	}
}
