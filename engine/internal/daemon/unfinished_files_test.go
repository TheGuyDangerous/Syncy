package daemon

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func startPatient(t *testing.T, hold time.Duration) (a, b *device) {
	t.Helper()
	devices := startDevices(t, 2)
	for _, d := range devices {
		d.engine.SetPatience(scanner.Patience{
			Quiet: 500 * time.Millisecond, Rest: time.Second, Hold: hold, Open: time.Second,
		})
	}
	return devices[0], devices[1]
}

func (d *device) grow(t *testing.T, name string) (finish func() string) {
	t.Helper()
	f, err := os.Create(d.path(name))
	if err != nil {
		t.Fatal(err)
	}
	quit, written := make(chan struct{}), make(chan string)
	go func() {
		defer f.Close()
		text := ""
		for {
			select {
			case <-quit:
				written <- text
				return
			case <-time.After(20 * time.Millisecond):
				n, _ := f.WriteString("one more line\n")
				text += "one more line\n"[:n]
			}
		}
	}()
	return func() string { close(quit); return <-written }
}

func exchangeAtRest(t *testing.T, a, b *device) {
	t.Helper()
	for range 2 {
		time.Sleep(time.Second)
		exchange(t, a, b)
	}
}

func TestSlowlyWrittenFilesArriveOnceAndComplete(t *testing.T) {
	a, b := startPatient(t, time.Hour)
	a.write(t, "film.mov", "the good film")
	exchange(t, a, b)

	finishOld, finishNew := a.grow(t, "film.mov"), a.grow(t, "new.mov")
	for range 4 {
		exchange(t, a, b)
		b.wantFiles(t, files{"film.mov": "the good film"})
	}
	for _, d := range []*device{a, b} {
		if s := statusOf(t, d.Daemon).Syncs[0]; s.State != activity.Waiting || s.FilesWaiting != 2 || s.WaitingFor != "film.mov" || s.LastError != "" {
			t.Errorf("device %s: status = %+v, want waiting for both files", d.name, s)
		}
	}
	want := files{"film.mov": finishOld(), "new.mov": finishNew()}
	exchangeAtRest(t, a, b)
	wantEverywhere(t, []*device{a, b}, want)
	versions, err := b.engine.FolderVersions(sharedFolder, "film.mov")
	if err != nil || len(versions) != 1 || versions[0].Size != int64(len("the good film")) {
		t.Errorf("kept versions = %+v, %v, want only the good film", versions, err)
	}
}

func TestFileThatNeverRestsStillArrivesWithoutCopies(t *testing.T) {
	a, b := startPatient(t, 3*time.Second)
	finish := a.grow(t, "app.log")
	sizes := map[int]bool{}
	for deadline := time.Now().Add(pullTimeout); len(sizes) < 3 && time.Now().Before(deadline); {
		exchange(t, a, b)
		if log := b.read(t)["app.log"]; log != "" {
			sizes[len(log)] = true
		}
	}
	want := finish()
	if len(sizes) < 3 || !strings.HasPrefix(want, b.read(t)["app.log"]) {
		t.Errorf("sizes that arrived = %v", sizes)
	}
	exchangeAtRest(t, a, b)
	wantEverywhere(t, []*device{a, b}, files{"app.log": want})
}

func TestReceivedEditIsNotTakenForAnUnfinishedFile(t *testing.T) {
	a, b := startPatient(t, time.Hour)
	for _, text := range []string{"first", "second one", "the third"} {
		time.Sleep(50 * time.Millisecond)
		a.write(t, "notes.txt", text)
		time.Sleep(time.Second)
		exchange(t, a, b)
		if s := statusOf(t, a.Daemon).Syncs[0]; s.State != activity.UpToDate {
			t.Errorf("after %q: status = %+v, want up to date", text, s)
		}
		wantEverywhere(t, []*device{a, b}, files{"notes.txt": text})
	}
}
