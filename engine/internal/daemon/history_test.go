package daemon

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) wantHistory(t *testing.T, kind metadata.HistoryKind) metadata.HistoryEntry {
	t.Helper()
	d.record.Flush()
	entries, err := d.engine.History(kind, 0, 10)
	if err != nil || len(entries) != 1 {
		t.Fatalf("%s entries = %+v, %v, want one", kind, entries, err)
	}
	if time.Since(entries[0].Time) > time.Minute {
		t.Errorf("%s at %v, want just now", kind, entries[0].Time)
	}
	return entries[0]
}

func TestHistoryNamesFileFolderAndDeviceAfterARestart(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	b.write(t, "notes/a.txt", "hello")
	a.pull(t, b)
	a.pull(t, b)
	a.wantHistory(t, metadata.HistoryReceived)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}

	again, err := New(a.cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = again.Close() })
	e := again.wantHistory(t, metadata.HistoryReceived)
	if e.Path != "notes/a.txt" || e.FolderID != sharedFolder || e.DeviceID != b.DeviceID() {
		t.Errorf("received = %+v", e)
	}
	if e := again.wantHistory(t, metadata.HistorySync); e.Files != 1 || e.DeviceID != b.DeviceID() {
		t.Errorf("sync = %+v, want one file", e)
	}
}

func TestARestoredFileIsInTheHistory(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	b.write(t, "notes/a.txt", "first")
	a.pull(t, b)
	b.write(t, "notes/a.txt", "second")
	a.pull(t, b)
	a.restore(t, "notes/a.txt", 0)
	if e := a.wantHistory(t, metadata.HistoryRestored); e.Path != "notes/a.txt" || e.FolderID != sharedFolder {
		t.Errorf("restored = %+v", e)
	}
}

func TestHistoryKeepsTheReasonOfAFailedSync(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.dir = filepath.Join(t.TempDir(), "gone")
	a.setFolder(t, core.SendReceive, false)
	a.pull(t, b)
	a.pull(t, b)
	if e := a.wantHistory(t, metadata.HistoryError); e.FolderID != sharedFolder || e.Error == "" {
		t.Errorf("error = %+v, want the folder and the reason", e)
	}
}

func TestARoundThatEndsWithTheEngineIsNoError(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	ctx, stop := context.WithCancel(t.Context())
	conn, err := transport.Dial(ctx, a.id, b.addr, identity.ExpectPeer(b.DeviceID()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	stop()
	_, _ = a.engine.PullFolder(ctx, conn, sharedFolder)
	a.record.Flush()
	if entries, err := a.engine.History(metadata.HistoryError, 0, 10); err != nil || len(entries) != 0 {
		t.Errorf("errors = %+v, %v", entries, err)
	}
}
