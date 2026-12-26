package daemon

import (
	"os"
	"testing"
)

func TestEditStaysUntilTheOtherDeviceFetchesItIssue91(t *testing.T) {
	waitsFor(t, 91)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "old")
	exchange(t, a, b)

	a.write(t, "notes.txt", "a newer edit")
	a.pull(t, b)
	a.pull(t, b)
	a.wantFiles(t, files{"notes.txt": "a newer edit"})

	exchange(t, a, b)
	wantEverywhere(t, devices, files{"notes.txt": "a newer edit"})
}

func TestStaleThirdDeviceGetsTheNewestEditIssue101(t *testing.T) {
	waitsFor(t, 101)
	devices := startDevices(t, 3)
	a, b, stale := devices[0], devices[1], devices[2]
	a.write(t, "notes.txt", "old")
	exchange(t, a, b)
	exchange(t, a, stale)

	a.write(t, "notes.txt", "a newer edit")
	exchange(t, a, b)

	exchange(t, stale, b)
	exchange(t, stale, a)
	exchange(t, a, b)
	wantEverywhere(t, devices, files{"notes.txt": "a newer edit"})
}

func TestDeletedFileGoesOnTheOtherDeviceIssue105(t *testing.T) {
	waitsFor(t, 105)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "kept.txt", "stays")
	a.write(t, "gone.txt", "not needed any more")
	exchange(t, a, b)

	if err := os.Remove(a.path("gone.txt")); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	exchange(t, a, b)
	exchange(t, b, a)
	wantEverywhere(t, devices, files{"kept.txt": "stays"})
}

func TestRenamedFileIsRenamedOnTheOtherDeviceIssue105(t *testing.T) {
	waitsFor(t, 105)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "kept.txt", "stays")
	a.write(t, "before.txt", "the same content")
	exchange(t, a, b)

	if err := os.Rename(a.path("before.txt"), a.path("after.txt")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	exchange(t, a, b)
	exchange(t, b, a)
	wantEverywhere(t, devices, files{"kept.txt": "stays", "after.txt": "the same content"})
}
