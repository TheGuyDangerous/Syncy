package monitor

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

type watched struct {
	*Monitor
	dir         string
	told, scans atomic.Int32
	alone       atomic.Bool
	waiting     atomic.Bool
}

func start(t *testing.T) *watched {
	t.Helper()
	sc, err := scanner.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &watched{dir: t.TempDir()}
	w.Monitor = &Monitor{
		Watch:    func() (*fswatch.Watcher, error) { return fswatch.New(w.dir) },
		Watching: func() {},
		Wanted:   func() bool { return !w.alone.Load() },
		Tell:     func() { w.told.Add(1) },
		Scan: func() (*scanner.Index, error) {
			w.scans.Add(1)
			idx, err := sc.Scan(w.dir)
			if err == nil && w.waiting.Load() {
				delete(idx.Files, "film.mov")
				idx.Waiting["film.mov"] = true
			}
			return idx, err
		},
	}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error)
	go func() { ended <- w.Run(ctx) }()
	t.Cleanup(func() {
		stop()
		if err := <-ended; err != nil {
			t.Errorf("Run: %v", err)
		}
	})
	w.wait(t, "the start", 1)
	return w
}

func (w *watched) wait(t *testing.T, what string, times int32) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); w.told.Load() < times; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%s: told %d times, want %d", what, w.told.Load(), times)
		}
	}
}

func (w *watched) write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(w.dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestChangeIsToldOnceAndOnlyWhenTheContentDiffers(t *testing.T) {
	w := start(t)
	w.write(t, "a.txt", "one")
	w.wait(t, "a new file", 2)
	w.write(t, "a.txt", "two")
	w.wait(t, "an edit", 3)
	w.write(t, "a.txt", "two")
	time.Sleep(3 * shortestPause)
	if told := w.told.Load(); told != 3 {
		t.Errorf("told %d times, want 3", told)
	}
}

func TestUnfinishedFileIsToldWhenItIsComplete(t *testing.T) {
	w := start(t)
	w.write(t, "a.txt", "one")
	w.wait(t, "the first look", 2)
	w.waiting.Store(true)
	w.write(t, "film.mov", "half")
	time.Sleep(3 * shortestPause)
	if told := w.told.Load(); told != 2 {
		t.Fatalf("told %d times about an unfinished file", told-2)
	}
	w.waiting.Store(false)
	w.wait(t, "the complete file", 3)
}

func TestALargeFolderIsNotReadAllTheTime(t *testing.T) {
	for took, want := range map[time.Duration]time.Duration{
		10 * time.Millisecond:   shortestPause,
		2500 * time.Millisecond: 4500 * time.Millisecond,
		time.Hour:               longestPause,
	} {
		if got := pauseAfter(took); got != want {
			t.Errorf("after a look of %s it rests for %s, want %s", took, got, want)
		}
	}
}

func TestNothingIsReadWhileNobodyListens(t *testing.T) {
	w := start(t)
	w.alone.Store(true)
	w.write(t, "a.txt", "one")
	time.Sleep(2 * shortestPause)
	if scans := w.scans.Load(); scans != 0 {
		t.Errorf("read the folder %d times", scans)
	}
}
