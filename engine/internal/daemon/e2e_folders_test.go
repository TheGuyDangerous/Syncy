package daemon

import (
	"fmt"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestFolderWith250FilesArrivesIssue85(t *testing.T) {
	waitsFor(t, 85)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]

	want := files{}
	for i := range 250 {
		name := fmt.Sprintf("photos/%03d.txt", i)
		want[name] = fmt.Sprintf("photo number %d", i)
		a.write(t, name, want[name])
	}
	b.pull(t, a)
	b.wantFiles(t, want)

	want["later.txt"] = "added afterwards"
	a.write(t, "later.txt", want["later.txt"])
	b.pull(t, a)
	b.wantFiles(t, want)
}

func changeBothSides(t *testing.T, a, b *device) {
	t.Helper()
	a.write(t, "new on a.txt", "from a")
	b.write(t, "shared.txt", "original, changed on b")
	b.write(t, "new on b.txt", "from b")
	exchange(t, a, b)
}

var (
	onlyChangesOfA = files{
		"shared.txt":   "original",
		"new on a.txt": "from a",
	}
	changesOfBoth = files{
		"shared.txt":   "original, changed on b",
		"new on a.txt": "from a",
		"new on b.txt": "from b",
	}
)

func TestSendOnlyFolderIsNeverChangedByOthersIssue86(t *testing.T) {
	waitsFor(t, 86)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "shared.txt", "original")
	exchange(t, a, b)

	a.setFolder(t, core.SendOnly, false)
	changeBothSides(t, a, b)
	a.wantFiles(t, onlyChangesOfA)
	b.wantFiles(t, changesOfBoth)
}

func TestReceiveOnlyFolderKeepsItsChangesIssue86(t *testing.T) {
	waitsFor(t, 86)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "shared.txt", "original")
	exchange(t, a, b)

	b.setFolder(t, core.ReceiveOnly, false)
	changeBothSides(t, a, b)
	a.wantFiles(t, onlyChangesOfA)
	b.wantFiles(t, changesOfBoth)
}

func TestPausedFolderStandsStillUntilResumedIssue86(t *testing.T) {
	waitsFor(t, 86)
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "shared.txt", "original")
	exchange(t, a, b)

	b.setFolder(t, core.SendReceive, true)
	a.write(t, "shared.txt", "original, changed on a")
	b.write(t, "new on b.txt", "from b")
	exchange(t, a, b)
	a.wantFiles(t, files{"shared.txt": "original, changed on a"})
	b.wantFiles(t, files{"shared.txt": "original", "new on b.txt": "from b"})

	b.setFolder(t, core.SendReceive, false)
	exchange(t, a, b)
	wantEverywhere(t, devices, files{
		"shared.txt":   "original, changed on a",
		"new on b.txt": "from b",
	})
}
