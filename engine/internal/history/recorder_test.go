package history

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func newRecorder(t *testing.T) (*activity.Tracker, func() []string) {
	t.Helper()
	store, err := metadata.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.PutFolder(core.Folder{ID: "docs", Label: "Documents", Path: "/docs"}); err != nil {
		t.Fatal(err)
	}
	if err := store.PutDevice(core.Device{ID: "L", Name: "Laptop", Trusted: true}); err != nil {
		t.Fatal(err)
	}
	r, tracker := New(store), activity.New()
	tracker.SetRecorder(r.Record)
	seen := int64(0)
	return tracker, func() (news []string) {
		t.Helper()
		r.Flush()
		entries, err := store.History("", 0, 100)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range slices.Backward(entries) {
			if e.ID > seen {
				seen = e.ID
				news = append(news, fmt.Sprintf("%s %s/%s %s%d%s", e.Kind, e.Folder, e.Device, e.Path, e.Files, e.Error))
			}
		}
		return news
	}
}

func expect(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("history = %q, want %q", got, want)
	}
}

func TestRoundsThatDidSomethingAreKept(t *testing.T) {
	tracker, news := newRecorder(t)
	tracker.Start("docs", "L").Finish(nil)
	expect(t, news())

	run := tracker.Start("docs", "L")
	run.FileReceived("a.txt")
	run.FileReceived("b.sync-conflict-1.txt")
	run.Conflict("b.sync-conflict-1.txt")
	run.Finish(nil)
	expect(t, news(),
		"received Documents/Laptop a.txt0",
		"conflict Documents/Laptop b.sync-conflict-1.txt0",
		"sync Documents/Laptop 2",
	)
	tracker.FileRestored("docs", "a.txt")
	expect(t, news(), "restored Documents/ a.txt0")
}

func TestTheSameErrorIsKeptOnceUntilASyncWorks(t *testing.T) {
	tracker, news := newRecorder(t)
	for range 3 {
		tracker.Start("docs", "L").Finish(errors.New("disk full"))
	}
	expect(t, news(), "error Documents/Laptop 0disk full")
	tracker.Start("docs", "L").Skip(errors.New("not offered"))
	expect(t, news())
	tracker.Start("docs", "L").Finish(nil)
	expect(t, news(), "sync Documents/Laptop 0")
	tracker.Start("docs", "L").Finish(errors.New("disk full"))
	expect(t, news(), "error Documents/Laptop 0disk full")
}

func TestAFolderThatIsBackIsKept(t *testing.T) {
	tracker, news := newRecorder(t)
	gone := errors.New("cannot read")
	for range 2 {
		tracker.FolderRead("docs", gone)
		tracker.Start("docs", "L").Finish(gone)
	}
	expect(t, news(), "error Documents/ 0cannot read")
	tracker.FolderRead("docs", nil)
	tracker.Start("docs", "L").Finish(nil)
	expect(t, news(), "sync Documents/Laptop 0")
}

func TestAnErrorOfTheSyncPortIsKept(t *testing.T) {
	tracker, news := newRecorder(t)
	tracker.SyncPort(":1", errors.New("address already in use"))
	expect(t, news(), "error / 0address already in use")
}
