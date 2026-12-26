package daemon

import (
	"os"
	"runtime"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestEditStaysUntilTheOtherDeviceCanStoreIt(t *testing.T) {
	cases := map[string]struct{ hinder, help func(t *testing.T, b *device) }{
		"other device is paused": {
			func(t *testing.T, b *device) { b.setFolder(t, core.SendReceive, true) },
			func(t *testing.T, b *device) { b.setFolder(t, core.SendReceive, false) },
		},
		"other device cannot store it": {
			func(t *testing.T, b *device) {
				if runtime.GOOS == "windows" || os.Geteuid() == 0 {
					t.Skip("rights cannot be taken away here")
				}
				t.Cleanup(func() { _ = os.Chmod(b.dir, 0o755) })
				b.allow(t, 0o555)
			},
			func(t *testing.T, b *device) { b.allow(t, 0o755) },
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			devices := startDevices(t, 2)
			a, b := devices[0], devices[1]
			a.write(t, "notes.txt", "old")
			exchange(t, a, b)

			a.write(t, "notes.txt", "a newer edit")
			a.write(t, "new.txt", "made on a")
			c.hinder(t, b)
			for range 3 {
				exchange(t, a, b)
			}
			a.wantFiles(t, files{"notes.txt": "a newer edit", "new.txt": "made on a"})
			b.wantFiles(t, files{"notes.txt": "old"})

			c.help(t, b)
			exchange(t, a, b)
			wantEverywhere(t, devices, files{"notes.txt": "a newer edit", "new.txt": "made on a"})
		})
	}
}

func (d *device) allow(t *testing.T, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(d.dir, mode); err != nil {
		t.Fatal(err)
	}
}

func TestEditStaysWhenTheOtherDeviceWasGone(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "old")
	exchange(t, a, b)

	a.write(t, "notes.txt", "a newer edit")
	if a.syncWithAddr(t.Context(), b.DeviceID(), "127.0.0.1:1") {
		t.Fatal("nobody should answer there")
	}
	a.pull(t, b)
	a.pull(t, b)
	a.wantFiles(t, files{"notes.txt": "a newer edit"})

	exchange(t, a, b)
	wantEverywhere(t, devices, files{"notes.txt": "a newer edit"})
}
