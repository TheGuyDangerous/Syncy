package daemon

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (d *device) unplug(t *testing.T) (plugIn func()) {
	t.Helper()
	drive := d.dir + "-drive"
	must(t, os.Rename(d.dir, drive))
	must(t, os.Mkdir(d.dir, 0o755))
	return func() {
		t.Helper()
		must(t, os.Remove(d.dir))
		must(t, os.Rename(drive, d.dir))
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (d *device) wantStopped(t *testing.T) {
	t.Helper()
	if s := statusOf(t, d.Daemon).Syncs[0]; s.State != activity.Failed || !strings.Contains(s.LastError, d.dir+" is not the folder that was added") {
		t.Errorf("status = %+v, want failed with the reason", s)
	}
	if entries, err := os.ReadDir(d.dir); err != nil || len(entries) != 0 {
		t.Errorf("the empty folder holds %v, %v", entries, err)
	}
}

func fiveFiles(t *testing.T, d *device, text string) files {
	t.Helper()
	want := files{}
	for i := range 5 {
		name := fmt.Sprintf("%d.txt", i)
		want[name] = fmt.Sprintf("%s of file %d", text, i)
		d.write(t, name, want[name])
	}
	return want
}

func TestDriveThatWasAwayGetsTheNewerFiles(t *testing.T) {
	for _, first := range []string{"the drive pulls first", "the other device pulls first"} {
		t.Run(first, func(t *testing.T) {
			devices := startDevices(t, 2)
			a, b := devices[0], devices[1]
			fiveFiles(t, a, "old text")
			exchange(t, a, b)

			plugIn := b.unplug(t)
			want := fiveFiles(t, a, "newer text")
			for range 2 {
				exchange(t, a, b)
				b.wantStopped(t)
			}
			b.setFolder(t, core.SendReceive, false)
			exchange(t, a, b)
			b.wantStopped(t)

			plugIn()
			if first == "the drive pulls first" {
				b.pull(t, a)
			} else {
				a.pull(t, b)
			}
			a.wantFiles(t, want)
			exchange(t, a, b)
			wantEverywhere(t, devices, want)
			if versions, err := a.engine.FolderVersions(sharedFolder, "1.txt"); err != nil || len(versions) != 0 {
				t.Errorf("versions on a = %v, %v, want none", versions, err)
			}
		})
	}
}

func TestEmptiedFolderIsFilledAgainAfterTheUserConfirmsIt(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	want := fiveFiles(t, a, "text")
	exchange(t, a, b)
	b.unplug(t)
	exchange(t, a, b)
	b.wantStopped(t)

	must(t, b.engine.ConfirmFolder(sharedFolder))
	exchange(t, a, b)
	wantEverywhere(t, devices, want)
	if s := statusOf(t, b.Daemon).Syncs[0]; s.State != activity.UpToDate {
		t.Errorf("status = %+v, want up to date", s)
	}
}
