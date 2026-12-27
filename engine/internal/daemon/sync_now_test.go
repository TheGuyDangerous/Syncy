package daemon

import (
	"errors"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
)

func withoutWatching(d *Daemon) {
	noRounds(d)
	d.openWatch = func(string) (*fswatch.Watcher, error) { return nil, fswatch.ErrTooMany }
}

func (d *folderDevice) syncNowWith(t *testing.T, folderID string) syncengine.SyncResult {
	t.Helper()
	result, err := d.engine.SyncNow(t.Context(), folderID, patience)
	if err != nil {
		t.Fatalf("SyncNow: %v", err)
	}
	return result
}

func TestSyncNowBringsBothSidesTogetherAtOnce(t *testing.T) {
	a, b, stopB := startConnected(t, withoutWatching)
	for _, folderID := range []string{"", "f"} {
		a.write(t, "of a"+folderID, "for b")
		b.write(t, "of b"+folderID, "for a")
		if result := a.syncNowWith(t, folderID); !result.Finished || len(result.Unreachable) != 0 {
			t.Errorf("result = %+v, want finished", result)
		}
		if !a.has("of b"+folderID, "for a")() {
			t.Error("the change of b should be here when the answer comes")
		}
		eventually(t, "the change of a", b.has("of a"+folderID, "for b"))
	}
	stopB()
	if result := a.syncNowWith(t, ""); !result.Finished || len(result.Unreachable) != 1 || result.Unreachable[0] != b.DeviceID() {
		t.Errorf("result = %+v, want b as unreachable", result)
	}
}

func TestSyncNowLeavesAPausedFolderAlone(t *testing.T) {
	a, b, _ := startConnected(t, withoutWatching)
	a.share(t, core.SendReceive, true)
	a.write(t, "of a", "stays")
	b.write(t, "of b", "stays")
	if _, err := a.engine.SyncNow(t.Context(), "f", patience); !errors.Is(err, syncengine.ErrPaused) {
		t.Errorf("SyncNow = %v, want %v", err, syncengine.ErrPaused)
	}
	a.syncNowWith(t, "")
	b.syncNowWith(t, "")
	time.Sleep(time.Second)
	a.expect(t, map[string]string{"of a": "stays"})
	b.expect(t, map[string]string{"of b": "stays"})
}

func TestFolderThatCannotBeWatchedIsComparedAndNamed(t *testing.T) {
	a, b, _ := startConnected(t, func(d *Daemon) {
		withoutWatching(d)
		d.interval = testInterval
	})
	a.write(t, "doc.txt", "saved")
	eventually(t, "the next comparison", b.has("doc.txt", "saved"))
	eventually(t, "the status names the folder", func() bool {
		unwatched := statusOf(t, a.Daemon).Unwatched
		return len(unwatched) == 1 && unwatched[0].FolderID == "f" && unwatched[0].Reason == fswatch.ErrTooMany.Error()
	})
	a.share(t, core.SendReceive, true)
	eventually(t, "a paused folder is not named", func() bool { return len(statusOf(t, a.Daemon).Unwatched) == 0 })
}
