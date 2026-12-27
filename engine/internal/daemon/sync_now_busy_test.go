package daemon

import (
	"strconv"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func TestSyncNowAlsoSendsAFileThatWasSavedAgainAndAgain(t *testing.T) {
	a, b, _ := startConnected(t, func(d *Daemon) {
		noRounds(d)
		d.engine.SetPatience(scanner.Patience{Quiet: 100 * time.Millisecond, Rest: 200 * time.Millisecond})
	})
	const saves = 6
	for i := range saves {
		a.write(t, "doc.txt", "save "+strconv.Itoa(i))
		time.Sleep(1500 * time.Millisecond)
	}
	last := b.has("doc.txt", "save "+strconv.Itoa(saves-1))
	if last() {
		t.Fatal("the file should have been left to the next round")
	}
	a.syncNowWith(t, "")
	eventually(t, "the last save", last)
}
