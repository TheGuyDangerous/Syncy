package scanner

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func TestFileThatNeverRestsIsOpenFromTimeToTime(t *testing.T) {
	w := watchOne(t)
	opened := 0
	for at := time.Duration(0); at < time.Hour; at += 30 * time.Second {
		now := w.start.Add(at)
		if _, open := w.look("f", seen{size: int64(at.Seconds()) * 100, mod: now}, now, true); open {
			opened++
		}
	}
	if opened < 6 || opened > 12 {
		t.Errorf("open in %d of 120 rounds, want two rounds every eleven minutes", opened)
	}
}

func TestLargeFileIsHeldAsLongAsItGrowsFast(t *testing.T) {
	w := watchOne(t)
	for at := time.Duration(0); at < 5*time.Hour; at += 30 * time.Second {
		now := w.start.Add(at)
		if _, open := w.look("f", seen{size: int64(at.Seconds()) * 100_000, mod: now}, now, true); open {
			t.Fatalf("a growing recording was open after %s", at)
		}
	}
}

func TestReceivedFileIsReadyAtOnce(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, 0)
	w.placed("f", seen{size: 9, mod: w.start.Add(time.Second)})
	w.want("ready", time.Second, 9, time.Second)
}

func TestOnlyHandedOutStatesOfTheLastTimeAreKnown(t *testing.T) {
	w := watchOne(t)
	first, second := hashing.OfString("1"), hashing.OfString("2")
	w.want("watched", 0, 1, 0)
	w.want("open", 11*time.Minute, 2, 11*time.Minute)
	w.give("f", first)
	w.want("open", 23*time.Minute, 3, 23*time.Minute)
	w.give("f", second)
	if w.gave("f", first) || !w.gave("f", second) {
		t.Error("want only the second state")
	}
}

func TestFileThatNeverRestsStaysOutOfALookBetweenRounds(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "app.log", []byte("0"))
	defer keepWriting(t, filepath.Join(root, "app.log"))()
	settling := NewSettling(Patience{Quiet: 100 * time.Millisecond, Rest: time.Hour, Open: time.Hour})
	between, round := newScanner(t, WithSettling(settling), HoldUnfinished()), newScanner(t, WithSettling(settling))
	for range 2 {
		for sc, sent := range map[*Scanner]bool{between: false, round: true} {
			idx, err := sc.Scan(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := idx.Files["app.log"]; ok && !sent || !ok && !idx.Waiting["app.log"] {
				t.Errorf("between rounds: %v, files %v, waiting %v", !sent, idx.Files, idx.Waiting)
			}
		}
	}
	if idx, err := round.Scan(root); err != nil || len(idx.Files) != 1 {
		t.Errorf("a round should still take it: %v, %v", idx, err)
	}
}
