package daemon

import (
	"os"
	"testing"
)

func (d *device) restore(t *testing.T, name string, version int) {
	t.Helper()
	versions, err := d.engine.FolderVersions(sharedFolder, name)
	if err != nil || version >= len(versions) {
		t.Fatalf("versions of %s = %v, %v", name, versions, err)
	}
	if _, err := d.engine.RestoreVersion(sharedFolder, name, versions[version].Stamp); err != nil {
		t.Fatal(err)
	}
}

func TestRestoredFileGoesToTheOtherDevices(t *testing.T) {
	devices := startDevices(t, 3)
	a, b, c := devices[0], devices[1], devices[2]
	for _, text := range []string{"first", "second", "third"} {
		a.write(t, "notes.txt", text)
		exchange(t, a, b)
		exchange(t, a, c)
	}

	b.restore(t, "notes.txt", 1)
	exchange(t, b, a)
	exchange(t, a, c)
	wantEverywhere(t, devices, files{"notes.txt": "first"})

	b.restore(t, "notes.txt", 0)
	exchange(t, a, b)
	exchange(t, c, a)
	wantEverywhere(t, devices, files{"notes.txt": "third"})
}

func TestRestoredFileThatWasGoneGoesToTheOtherDevice(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "docs/notes.txt", "first")
	exchange(t, a, b)
	a.write(t, "docs/notes.txt", "second")
	exchange(t, a, b)
	for _, d := range devices {
		if err := os.RemoveAll(d.path("docs")); err != nil {
			t.Fatal(err)
		}
	}
	b.restore(t, "docs/notes.txt", 0)
	exchange(t, a, b)
	wantEverywhere(t, devices, files{"docs/notes.txt": "first"})
}
