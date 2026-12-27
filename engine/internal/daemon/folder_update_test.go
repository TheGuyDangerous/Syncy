package daemon

import (
	"os"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func (d *device) setFolderOfOldVersion(t *testing.T) {
	t.Helper()
	d.dir = t.TempDir()
	must(t, d.store.PutFolder(core.Folder{ID: sharedFolder, Path: d.dir}))
}

func TestExistingFolderGoesOnWithoutAQuestion(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	for _, d := range devices {
		d.setFolderOfOldVersion(t)
		d.write(t, "of "+d.name+".txt", d.name)
	}
	exchange(t, a, b)
	wantEverywhere(t, devices, files{"of a.txt": "a", "of b.txt": "b"})
	for _, d := range devices {
		if _, err := os.Stat(d.path(fsafe.MarkFile)); err != nil {
			t.Error(err)
		}
	}
}

func TestDriveIsAwayDuringTheUpdate(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	b.setFolderOfOldVersion(t)
	b.write(t, "of b.txt", "b")
	a.write(t, "of a.txt", "a")

	plugIn := b.unplug(t)
	exchange(t, a, b)
	b.wantStopped(t)
	plugIn()
	exchange(t, a, b)
	wantEverywhere(t, devices, files{"of a.txt": "a", "of b.txt": "b"})
}

func TestFoldersAreMarkedAtTheStart(t *testing.T) {
	network := &localNetwork{here: map[string]string{}}
	d, stop := network.start(t, t.TempDir())
	d.write(t, "notes.txt", "text")
	must(t, d.store.PutFolder(core.Folder{ID: "f", Path: d.dir}))
	stop()
	again, _ := network.start(t, d.cfg.DataDir)
	eventually(t, "a mark", func() bool {
		mark, err := again.store.FolderMark("f")
		return err == nil && mark != "" && d.has(fsafe.MarkFile, mark+"\n")()
	})
}
