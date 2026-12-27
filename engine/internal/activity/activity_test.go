package activity

import (
	"errors"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

var (
	folders = []core.Folder{{ID: "docs"}}
	devices = []core.Device{{ID: "laptop", Trusted: true}, {ID: "stranger"}}
)

func only(t *testing.T, tr *Tracker) Sync {
	t.Helper()
	syncs := tr.Status(folders, devices).Syncs
	if len(syncs) != 1 {
		t.Fatalf("syncs = %+v, want one for the trusted device", syncs)
	}
	return syncs[0]
}

func TestRunMovesThroughStates(t *testing.T) {
	tr := New()
	if s := only(t, tr); s.State != Idle || s.DeviceID != "laptop" {
		t.Fatalf("before any round = %+v, want idle", s)
	}

	run := tr.Start("docs", "laptop")
	run.Planned(2, 300)
	run.Received(100)
	run.FileReceived("a.txt")
	if s := only(t, tr); s.State != Syncing || s.FilesLeft != 1 || s.BytesLeft != 200 || s.BytesPerSecond <= 0 {
		t.Fatalf("during the round = %+v, want 1 file and 200 bytes left with a speed", s)
	}

	run.Finish(errors.New("disk full"))
	if s := only(t, tr); s.State != Failed || s.LastError != "disk full" || !s.LastSuccess.IsZero() {
		t.Fatalf("after a failure = %+v", s)
	}

	tr.Start("docs", "laptop").Finish(nil)
	if s := only(t, tr); s.State != UpToDate || s.LastError != "" || s.LastSuccess.IsZero() || s.FilesLeft != 0 {
		t.Fatalf("after a success = %+v", s)
	}

	tr.Start("docs", "laptop").Skip(errors.New("not offered"))
	if s := only(t, tr); s.State != Idle || s.LastError != "not offered" || s.LastSuccess.IsZero() {
		t.Fatalf("after a skipped round = %+v", s)
	}

	tr.ForgetFolder("docs")
	if s := only(t, tr); s.State != Idle || !s.LastSuccess.IsZero() {
		t.Fatalf("after the folder was removed = %+v, want nothing left of it", s)
	}
}

func TestUnfinishedFilesShowAsWaitingAndNotAsAnError(t *testing.T) {
	tr := New()
	run := tr.Start("docs", "laptop")
	run.WaitsFor([]string{"film.mov", "song.wav"})
	run.Finish(nil)
	if s := only(t, tr); s.State != Waiting || s.FilesWaiting != 2 || s.WaitingFor != "film.mov" || s.LastError != "" {
		t.Fatalf("with unfinished files = %+v, want waiting", s)
	}
	run = tr.Start("docs", "laptop")
	run.WaitsFor(nil)
	run.Finish(nil)
	if s := only(t, tr); s.State != UpToDate || s.FilesWaiting != 0 || s.WaitingFor != "" {
		t.Fatalf("after they were complete = %+v, want up to date", s)
	}
}

func TestUnreadableFolderFailsWithoutAnyDevice(t *testing.T) {
	tr := New()
	tr.FolderRead("docs", errors.New("cannot read"))
	syncs := tr.Status(folders, nil).Syncs
	if len(syncs) != 1 || syncs[0].State != Failed || syncs[0].LastError != "cannot read" {
		t.Fatalf("syncs = %+v, want the folder as failed", syncs)
	}
	tr.FolderRead("docs", nil)
	if s := only(t, tr); s.State != Idle {
		t.Fatalf("after it can be read again = %+v", s)
	}
}

func TestDevicesKeepLastSeenWhenOffline(t *testing.T) {
	tr := New()
	tr.DeviceSeen("laptop")
	tr.DeviceFailed("laptop", errors.New("timeout"))
	peers := tr.Status(folders, devices).Peers
	if len(peers) != 1 || peers[0].LastSeen.IsZero() || peers[0].LastError != "timeout" {
		t.Fatalf("peers = %+v", peers)
	}
}
