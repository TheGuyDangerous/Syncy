package daemon

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func (d *folderDevice) countArrivals(t *testing.T) (arrived func() map[string]int) {
	t.Helper()
	events, cancel := d.engine.Activity().Subscribe()
	return func() map[string]int {
		cancel()
		count := map[string]int{}
		for ev := range events {
			if ev.Type == activity.FileReceived {
				count[ev.Path]++
			}
		}
		return count
	}
}

func TestFileThatIsWrittenForAWhileIsSentOnce(t *testing.T) {
	a, b, _ := startConnected(t, func(d *Daemon) {
		d.interval = testInterval
		d.engine.SetPatience(scanner.Patience{Quiet: time.Second, Rest: 3 * time.Second, Hold: time.Hour, Open: time.Second})
	})
	a.write(t, "film.mov", "the good film")
	eventually(t, "the good film", func() bool {
		agreed, err := a.store.Agreed("f", b.DeviceID())
		return err == nil && len(agreed) == 1
	})
	arrived := b.countArrivals(t)

	film, err := os.OpenFile(filepath.Join(a.dir, "film.mov"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer film.Close()
	text := "the good film"
	for i := range 80 {
		if _, err := film.WriteString(" and more"); err != nil {
			t.Fatal(err)
		}
		text += " and more"
		if i%20 == 0 {
			a.write(t, "side.txt", text)
		}
		time.Sleep(100 * time.Millisecond)
	}
	eventually(t, "the whole film", b.has("film.mov", text))
	time.Sleep(2 * time.Second)
	want := map[string]string{"film.mov": text}
	for _, d := range []*folderDevice{a, b} {
		got := d.files(t)
		delete(got, "side.txt")
		if len(got) != 1 || got["film.mov"] != want["film.mov"] {
			t.Errorf("files = %d, want only the whole film", len(got))
		}
	}
	if count := arrived(); count["film.mov"] != 1 {
		t.Errorf("arrived %v times, want the film once", count)
	}
}
