package daemon

import (
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (d *device) wantContents(t *testing.T, name, main string, others ...string) {
	t.Helper()
	got := d.read(t)
	if got[name] != main {
		t.Errorf("device %s: %s = %q, want %q", d.name, name, got[name], main)
	}
	want := slices.Sorted(slices.Values(append(others, main)))
	if contents := slices.Sorted(maps.Values(got)); !slices.Equal(contents, want) {
		t.Errorf("device %s holds %q, want %q", d.name, contents, want)
	}
}

func TestEditStaysWhenOnlyAnotherDeviceFetchedIt(t *testing.T) {
	devices := startDevices(t, 3)
	a, b, other := devices[0], devices[1], devices[2]
	a.write(t, "notes.txt", "old")
	exchange(t, a, b)
	exchange(t, a, other)

	a.write(t, "notes.txt", "a newer edit")
	exchange(t, a, other)
	a.pull(t, b)
	a.wantFiles(t, files{"notes.txt": "a newer edit"})

	exchange(t, a, b)
	wantEverywhere(t, devices, files{"notes.txt": "a newer edit"})
}

func TestNewFileStaysWhenTheOtherDeviceNeverFetchedIt(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "of a")
	a.pull(t, b)

	b.write(t, "notes.txt", "of b")
	a.pull(t, b)
	a.wantContents(t, "notes.txt", "of a", "of b")
}

func TestUndoneEditStaysUndone(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "text")
	exchange(t, a, b)

	a.write(t, "notes.txt", "text with a mistake")
	b.pull(t, a)
	a.write(t, "notes.txt", "text")
	a.pull(t, b)
	a.wantContents(t, "notes.txt", "text", "text with a mistake")
	b.pull(t, a)
	b.wantContents(t, "notes.txt", "text", "text with a mistake")
}

func TestUndoOnTheReceivingDeviceIsNotIgnored(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "text")
	exchange(t, a, b)

	a.write(t, "notes.txt", "text with an idea")
	b.pull(t, a)
	b.write(t, "notes.txt", "text")
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(b.path("notes.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		exchange(t, a, b)
	}
	a.wantContents(t, "notes.txt", "text with an idea", "text")
	b.wantContents(t, "notes.txt", "text", "text")
}

func TestFolderAddedAgainWithOldFilesKeepsTheNewerOnes(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "newer text")
	exchange(t, a, b)

	if err := a.engine.RemoveFolder(sharedFolder); err != nil {
		t.Fatal(err)
	}
	a.dir = t.TempDir()
	a.setFolder(t, core.SendReceive, false)
	a.write(t, "notes.txt", "old backup")
	a.pull(t, b)
	a.wantContents(t, "notes.txt", "old backup", "newer text")
}
