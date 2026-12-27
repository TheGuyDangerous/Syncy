package scanner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

const windowsClockTick = 50 * time.Millisecond

type notes map[string]core.KnownFile

func (n notes) Recall(path string) (core.KnownFile, bool) { f, ok := n[path]; return f, ok }
func (n notes) Remember(path string, file core.KnownFile) { n[path] = file }
func (n notes) Forget(path string)                        { delete(n, path) }

func (n notes) forge(path string) hashing.Hash {
	file := n[path]
	file.Hash = hashing.OfString("from memory")
	n[path] = file
	return file.Hash
}

func writeDated(t *testing.T, dir, name, content string, age time.Duration) {
	t.Helper()
	writeFile(t, dir, name, []byte(content))
	at := time.Now().Add(-age).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(dir, name), at, at); err != nil {
		t.Fatal(err)
	}
}

func scanWith(t *testing.T, n notes, dir string) *Index {
	t.Helper()
	idx, err := newScanner(t, WithMemory(n)).Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestOnlyChangedFilesAreRead(t *testing.T) {
	const day = 24 * time.Hour
	for name, change := range map[string]func(t *testing.T, dir string){
		"other size":                 func(t *testing.T, dir string) { writeDated(t, dir, "a.txt", "longer", day) },
		"same size":                  func(t *testing.T, dir string) { writeDated(t, dir, "a.txt", "new", day-time.Hour) },
		"same size and the old date": func(t *testing.T, dir string) { writeDated(t, dir, "a.txt", "new", day) },
	} {
		t.Run(name, func(t *testing.T) {
			dir, known := t.TempDir(), notes{}
			writeDated(t, dir, "a.txt", "old", day)
			before := scanWith(t, known, dir).Files["a.txt"]
			forged := known.forge("a.txt")
			again := scanWith(t, known, dir).Files["a.txt"]
			if again.Hash != forged || len(again.Blocks) != 1 || !again.ModTime.Equal(before.ModTime) || again.Mode != before.Mode {
				t.Errorf("unchanged file = %+v, want it from memory", again)
			}
			time.Sleep(windowsClockTick)
			change(t, dir)
			got := scanWith(t, known, dir).Files["a.txt"].Hash
			if data, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || got != hashing.OfBytes(data) {
				t.Errorf("the change was missed: %s, %v", got.Short(), err)
			}
		})
	}
}

func TestDateThatALaterSaveCouldRepeatIsNotRemembered(t *testing.T) {
	dir, known := t.TempDir(), notes{}
	writeFile(t, dir, "now.txt", []byte("saved now"))
	writeDated(t, dir, "future.txt", "wrong clock", -24*time.Hour)
	scanWith(t, known, dir)
	if _, ok := known["now.txt"]; ok || len(known) != 1 {
		t.Errorf("remembered %v, want only future.txt", known)
	}
}
