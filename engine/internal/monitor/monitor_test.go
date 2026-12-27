package monitor

import (
	"testing"
	"time"
)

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
		500 * time.Millisecond:  4500 * time.Millisecond,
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
