package session

import (
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func scanLog(t *testing.T, sc *scanner.Scanner, dir, content string) *scanner.Index {
	t.Helper()
	writeFile(t, dir, "app.log", []byte(content))
	idx, err := sc.Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestOwnUnfinishedStateDoesNotComeBackAsACopy(t *testing.T) {
	for name, open := range map[string]time.Duration{"still open": time.Hour, "waiting again": 0} {
		t.Run(name, func(t *testing.T) {
			const hold = 500 * time.Millisecond
			settling := scanner.NewSettling(scanner.Patience{Quiet: 50 * time.Millisecond, Rest: time.Hour, Hold: hold, Open: open})
			sc, err := scanner.New(nil, scanner.WithSettling(settling))
			if err != nil {
				t.Fatal(err)
			}
			here, there := t.TempDir(), t.TempDir()
			scanLog(t, sc, here, "1")
			if idx := scanLog(t, sc, here, "12"); !idx.Waiting["app.log"] {
				t.Fatalf("files = %v, want the file to wait", idx.Files)
			}
			time.Sleep(hold)
			if idx := scanLog(t, sc, here, "123"); idx.Files["app.log"].Hash != hashing.OfString("123") {
				t.Fatalf("files = %v, want the state that is handed out", idx.Files)
			}
			writeFile(t, there, "app.log", []byte("123"))
			local := scanLog(t, sc, here, "1234")

			agreed := map[string]core.Agreed{"app.log": {Hash: hashing.OfString("1")}}
			stats, err := Pull(testContext(t), connectTo(t, share(t, there)), "f", here, local, WithAgreed(agreed), WithConflictNaming("me"))
			if err != nil {
				t.Fatal(err)
			}
			if stats.Conflicts != 0 || stats.FilesUpdated != 0 || stats.Agreed["app.log"].Hash != hashing.OfString("123") {
				t.Errorf("stats = %+v, want no copy and the state agreed", stats)
			}
		})
	}
}

func TestUnfinishedFileStaysAsItIs(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "film.mov", []byte("of the other device"))
	writeFile(t, src, "busy/song.wav", []byte("in a directory that is in use"))
	writeFile(t, dst, "film.mov", []byte("half"))
	local := scanDir(t, dst)
	delete(local.Files, "film.mov")
	local.Waiting = map[string]bool{"film.mov": true, "busy": true}
	stats, err := Pull(testContext(t), connectTo(t, share(t, src)), "f", dst, local, WithAgreed(map[string]core.Agreed{}))
	if err != nil {
		t.Fatal(err)
	}
	if got := readFileAt(t, dst+"/film.mov"); got != "half" || !stats.Waiting["film.mov"] || len(stats.Failed)+len(stats.Agreed) != 0 {
		t.Errorf("film.mov = %q, stats = %+v", got, stats)
	}
}
